package application

import (
	"context"
	"fmt"
	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/repository"
	"keyrotation/scheduler"
	"testing"
	"time"
)

func TestBug03SwitchRollbackAndBatchStatus(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	fixed := time.Unix(1700000000, 123)
	current := fixed
	app.clock = func() time.Time { return current }
	ctx := context.Background()
	_ = app.RegisterScope(ctx, "s", "scope")
	_ = app.RegisterKey(ctx, "s", "k", "AES", "enc")
	prep := func(id domain.VersionID) {
		if err := app.RegisterVersion(ctx, "s", "k", id); err != nil {
			t.Fatal(err)
		}
		if err := app.PreEnableVersion(ctx, "s", id, fixed.Add(-time.Hour), fixed.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if err := app.PromoteToCandidate(ctx, "s", id); err != nil {
			t.Fatal(err)
		}
	}
	prep("old")
	if err := app.SwitchPrimary(ctx, "s", "old"); err != nil {
		t.Fatal(err)
	}
	current = fixed.Add(time.Second)
	prep("new")
	if err := store.CreateEnablementWindow(ctx, domain.EnablementWindow{ID: "win-grace-old", KeyVersionID: "old"}); err != nil {
		t.Fatal(err)
	}
	if err := app.SwitchPrimary(ctx, "s", "new"); err == nil {
		t.Fatal("expected window conflict")
	}
	oldV, _ := store.GetVersion(ctx, "old")
	newV, _ := store.GetVersion(ctx, "new")
	if oldV.State != domain.StatePrimary || newV.State != domain.StateCandidate {
		t.Fatalf("transaction leaked: %s %s", oldV.State, newV.State)
	}
	batch, err := store.GetSwitchBatch(ctx, domain.BatchID("batch-"+fmt.Sprint(current.UnixNano())))
	if err != nil || batch.Status != domain.BatchFailed {
		t.Fatalf("batch status: %#v %v", batch, err)
	}
}
