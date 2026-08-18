package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/repository"
	"keyrotation/scheduler"
)

// prepVersion takes a version through Registered -> PreEnabled -> Candidate.
func prepVersion(t *testing.T, app *Service, ctx context.Context, scopeID domain.ScopeID, keyID domain.KeyID, versionID domain.VersionID, fixed time.Time) {
	t.Helper()
	if err := app.RegisterVersion(ctx, scopeID, keyID, versionID); err != nil {
		t.Fatalf("register %s: %v", versionID, err)
	}
	if err := app.PreEnableVersion(ctx, scopeID, versionID, fixed.Add(-time.Hour), fixed.Add(time.Hour)); err != nil {
		t.Fatalf("preenable %s: %v", versionID, err)
	}
	if err := app.PromoteToCandidate(ctx, scopeID, versionID); err != nil {
		t.Fatalf("candidate %s: %v", versionID, err)
	}
}

// reopenStore closes the current store and opens a fresh one over the same dir,
// replaying the journal — simulating a process restart.
func reopenStore(t *testing.T, dir string) *repository.FileStore {
	t.Helper()
	store2, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	return store2
}

// TestSwitchPersistsAcrossRestart verifies that a committed switch survives a
// restart: the tx_commit record is replayed and old/new versions and the grace
// window all come back consistent with the in-memory view before close.
func TestSwitchPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	fixed := time.Unix(1700000000, 0)
	app.clock = func() time.Time { return fixed }
	ctx := context.Background()

	if err := app.RegisterScope(ctx, "s", "scope"); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterKey(ctx, "s", "k", "AES", "enc"); err != nil {
		t.Fatal(err)
	}
	prepVersion(t, app, ctx, "s", "k", "old", fixed)
	if err := app.SwitchPrimary(ctx, "s", "old"); err != nil {
		t.Fatalf("switch old: %v", err)
	}
	fixed = fixed.Add(time.Second)
	prepVersion(t, app, ctx, "s", "k", "new", fixed)
	if err := app.SwitchPrimary(ctx, "s", "new"); err != nil {
		t.Fatalf("switch new: %v", err)
	}

	// In-memory view before close (the source of truth we must reproduce after restart).
	oldV, _ := store.GetVersion(ctx, "old")
	newV, _ := store.GetVersion(ctx, "new")
	if oldV.State != domain.StateGrace || newV.State != domain.StatePrimary {
		t.Fatalf("pre-restart states wrong: old=%s new=%s", oldV.State, newV.State)
	}
	win, err := store.GetEnablementWindow(ctx, "win-grace-old")
	if err != nil {
		t.Fatalf("grace window missing before restart: %v", err)
	}
	if !win.Allowed {
		t.Fatal("grace window not allowed before restart")
	}

	// Restart: reopen over the same dir and replay the journal.
	if err := store.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	store2 := reopenStore(t, dir)
	defer store2.Close()

	oldV2, _ := store2.GetVersion(ctx, "old")
	newV2, _ := store2.GetVersion(ctx, "new")
	if oldV2.State != domain.StateGrace || newV2.State != domain.StatePrimary {
		t.Fatalf("post-restart states diverged: old=%s new=%s (want Grace/Primary)", oldV2.State, newV2.State)
	}
	if oldV2.Version != oldV.Version || newV2.Version != newV.Version {
		t.Fatalf("post-restart version diverged: old %d/%d new %d/%d", oldV2.Version, oldV.Version, newV2.Version, newV.Version)
	}
	win2, err := store2.GetEnablementWindow(ctx, "win-grace-old")
	if err != nil {
		t.Fatalf("grace window missing after restart: %v", err)
	}
	if win2.KeyVersionID != "old" || !win2.Allowed {
		t.Fatalf("grace window diverged after restart: %#v", win2)
	}
}

// TestFailedSwitchLeavesNoJournalTrace verifies that a failed switch leaves no
// partial update in the persisted journal: after a restart, the old primary and
// the candidate remain unchanged and the batch is recorded as Failed.
func TestFailedSwitchLeavesNoJournalTrace(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	fixed := time.Unix(1700000000, 0)
	current := fixed
	app.clock = func() time.Time { return current }
	ctx := context.Background()

	if err := app.RegisterScope(ctx, "s", "scope"); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterKey(ctx, "s", "k", "AES", "enc"); err != nil {
		t.Fatal(err)
	}
	prepVersion(t, app, ctx, "s", "k", "old", fixed)
	if err := app.SwitchPrimary(ctx, "s", "old"); err != nil {
		t.Fatalf("switch old: %v", err)
	}
	current = fixed.Add(time.Second)
	prepVersion(t, app, ctx, "s", "k", "new", current)
	// Pre-existing grace window -> the new switch's window creation must conflict.
	if err := store.CreateEnablementWindow(ctx, domain.EnablementWindow{ID: "win-grace-old", KeyVersionID: "old"}); err != nil {
		t.Fatal(err)
	}
	batchID := domain.BatchID(fmt.Sprintf("batch-%d", current.UnixNano()))
	if err := app.SwitchPrimary(ctx, "s", "new"); err == nil {
		t.Fatal("expected window conflict")
	}

	// Restart: the failed tx_commit must never have been written, so the
	// version updates it attempted must be entirely absent.
	if err := store.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	store2 := reopenStore(t, dir)
	defer store2.Close()

	oldV, _ := store2.GetVersion(ctx, "old")
	newV, _ := store2.GetVersion(ctx, "new")
	if oldV.State != domain.StatePrimary || newV.State != domain.StateCandidate {
		t.Fatalf("post-restart transaction leaked: old=%s new=%s (want Primary/Candidate)", oldV.State, newV.State)
	}
	// No grace window should have been created for the rolled-back old primary
	// beyond the one that pre-existed.
	batch, err := store2.GetSwitchBatch(ctx, batchID)
	if err != nil || batch.Status != domain.BatchFailed {
		t.Fatalf("post-restart batch status: %#v %v (want Failed)", batch, err)
	}
}

// TestEmptyTransactionCommitsCleanly verifies that a transaction that performs no
// writes commits without emitting a journal record and without corrupting state.
func TestEmptyTransactionCommitsCleanly(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	if err := store.CreateScope(ctx, domain.Scope{ID: "s", Name: "scope"}); err != nil {
		t.Fatal(err)
	}
	entriesBefore, err := store.LoadJournal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WithTx(ctx, func(tx domain.Store) error { return nil }); err != nil {
		t.Fatalf("empty tx: %v", err)
	}
	entriesAfter, err := store.LoadJournal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(entriesAfter) != len(entriesBefore) {
		t.Fatalf("empty tx wrote journal entries: before=%d after=%d", len(entriesBefore), len(entriesAfter))
	}
	sc, _ := store.GetScope(ctx, "s")
	if sc.Name != "scope" {
		t.Fatalf("state corrupted by empty tx: %#v", sc)
	}
}
