package application

import (
	"context"
	"errors"
	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/repository"
	"keyrotation/scheduler"
	"testing"
	"time"
)

func TestBug09DuplicateScopeKeepsSentinel(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	ctx := context.Background()
	if err = app.RegisterScope(ctx, "s", "scope"); err != nil {
		t.Fatal(err)
	}
	err = app.RegisterScope(ctx, "s", "again")
	if !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("lost sentinel identity: %v", err)
	}
}
