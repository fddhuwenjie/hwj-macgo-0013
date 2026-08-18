package application

import (
	"context"
	"errors"
	"keyrotation/audit"
	"keyrotation/repository"
	"keyrotation/scheduler"
	"testing"
	"time"
)

func TestBug05RetryPropagatesCancellation(t *testing.T) {
	dir := t.TempDir()
	store, err := repository.NewFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	al := audit.NewFileAuditLog(dir)
	app := NewService(store, al, scheduler.NewScheduler(store, al, time.Second))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	err = app.RetryOperation(ctx, func() error { return errors.New("retryable") }, 500*time.Millisecond)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled, got %v", err)
	}
	if time.Since(started) > 200*time.Millisecond {
		t.Fatalf("cancellation took %v", time.Since(started))
	}
}
