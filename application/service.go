package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"keyrotation/audit"
	"keyrotation/domain"
	"keyrotation/scheduler"
)

type Service struct {
	store   domain.Store
	audit   *audit.FileAuditLog
	sched   *scheduler.Scheduler
	mu      sync.Mutex
	clock   func() time.Time
}

func NewService(store domain.Store, auditLog *audit.FileAuditLog, sched *scheduler.Scheduler) *Service {
	return &Service{
		store: store,
		audit: auditLog,
		sched: sched,
		clock: time.Now,
	}
}

func (s *Service) now() time.Time {
	return s.clock()
}

func (s *Service) auditEvent(ctx context.Context, op, entity, entityID string, detail string) {
	s.audit.Append(ctx, audit.Record{
		Timestamp: s.now(),
		Operation: op,
		Entity:    entity,
		EntityID:  entityID,
		Detail:    detail,
	})
}

func (s *Service) withLock(fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return fn()
}

func (s *Service) wrapErr(err error, op string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return fmt.Errorf("%s: %w", op, err)
}
