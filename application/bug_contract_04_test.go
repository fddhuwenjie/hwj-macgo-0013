package application

import (
	"context"
	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/repository"
	"keyrotation/scheduler"
	"testing"
	"time"
)

func TestBug04LeaseGenerationBoundary(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	ctx := context.Background()
	_ = store.CreateVersion(ctx, domain.KeyVersion{ID: "v", ScopeID: "s", State: domain.StatePrimary, LeaseGeneration: 3})
	lease, err := app.CreateUsageLease(ctx, "s", "v", "holder", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if lease.LeaseGeneration != 3 {
		t.Fatalf("lease generation=%d", lease.LeaseGeneration)
	}
	old, _ := store.ListUsageLeases(ctx, "s", "v", 2)
	current, _ := store.ListUsageLeases(ctx, "s", "v", 3)
	if len(old) != 0 || len(current) != 1 {
		t.Fatalf("old=%d current=%d", len(old), len(current))
	}
}
