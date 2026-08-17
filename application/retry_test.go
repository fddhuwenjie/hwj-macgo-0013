package application

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"keyrotation/audit"
	"keyrotation/repository"
	"keyrotation/scheduler"
)

func TestRetryOperation(t *testing.T) {
	dir, _ := os.MkdirTemp("", "retry")
	defer os.RemoveAll(dir)
	store, _ := repository.NewFileStore(dir)
	auditLog := audit.NewFileAuditLog(dir)
	sched := scheduler.NewScheduler(store, auditLog, time.Millisecond*10)
	app := NewService(store, auditLog, sched)
	ctx := context.Background()
	count := 0
	err := app.RetryOperation(ctx, func() error {
		count++
		if count < 3 { return errors.New("fail") }
		return nil
	}, time.Second)
	if err != nil { t.Fatal(err) }
	if count != 3 { t.Fatalf("expected 3 attempts, got %d", count) }
}
