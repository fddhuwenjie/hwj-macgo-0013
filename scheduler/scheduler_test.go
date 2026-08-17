package scheduler

import (
	"context"
	"os"
	"testing"
	"time"

	"keyrotation/audit"
	"keyrotation/repository"
)

func TestSchedulerRun(t *testing.T) {
	dir, _ := os.MkdirTemp("", "sched")
	defer os.RemoveAll(dir)
	store, _ := repository.NewFileStore(dir)
	auditLog := audit.NewFileAuditLog(dir)
	s := NewScheduler(store, auditLog, time.Millisecond*10)
	ctx, cancel := context.WithCancel(context.Background())
	go s.Run(ctx)
	time.Sleep(time.Millisecond * 50)
	cancel()
}
