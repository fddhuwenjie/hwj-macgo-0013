package scheduler

import (
	"context"
	"sync"
	"time"

	"keyrotation/audit"
	"keyrotation/domain"
)

type Scheduler struct {
	store    domain.Store
	audit    *audit.FileAuditLog
	interval time.Duration
	mu       sync.Mutex
	running  bool
}

func NewScheduler(store domain.Store, auditLog *audit.FileAuditLog, interval time.Duration) *Scheduler {
	return &Scheduler{store: store, audit: auditLog, interval: interval}
}

func (s *Scheduler) Run(ctx context.Context) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.processDueRotations(ctx)
		}
	}
}

func (s *Scheduler) processDueRotations(ctx context.Context) {
	// 查找所有启用的轮换计划
	scopes, _ := s.store.ListScopes(ctx)
	now := time.Now()
	for _, sc := range scopes {
		plans, _ := s.store.ListRotationPlans(ctx, sc.ID)
		for _, plan := range plans {
			if plan.Enabled && plan.DueAt.Before(now) {
				// 执行轮换（简化：无操作，仅审计）
				s.audit.Append(ctx, audit.Record{
					Timestamp: now,
					Operation: "scheduler_due",
					Entity:    "rotation_plan",
					EntityID:  string(plan.ID),
					Detail:    "due",
				})
			}
		}
	}
}

func (s *Scheduler) RetryWithTimeout(ctx context.Context, fn func() error, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for {
		err := fn()
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(100 * time.Millisecond):
		}
	}
}
