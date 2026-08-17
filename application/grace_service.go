package application

import (
	"context"
	"time"

	"keyrotation/domain"
)

func (s *Service) EnterGrace(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID) error {
	return s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if v.State != domain.StatePrimary {
			return domain.ErrInvalidTransition
		}
		// 检查是否满足离开宽限的条件：活动租约低于阈值且确认达标
		leases, err := s.store.ListUsageLeases(ctx, scopeID, versionID, v.LeaseGeneration)
		if err != nil {
			return err
		}
		activeCount := 0
		now := s.now()
		for _, l := range leases {
			if l.ExpiresAt.After(now) {
				activeCount++
			}
		}
		confirmations, err := s.store.ListConfirmations(ctx, scopeID, versionID, v.LeaseGeneration)
		if err != nil {
			return err
		}
		if activeCount > 0 && len(confirmations) < 1 { // 最低确认门槛：至少1个确认
			return domain.ErrGraceConditions
		}
		v.State = domain.StateGrace
		v.StateChangedAt = s.now()
		v.UpdatedAt = s.now()
		v.Version++
		if err := s.store.UpdateVersion(ctx, v); err != nil {
			return err
		}
		s.auditEvent(ctx, "grace", "version", string(versionID), "entered grace")
		return nil
	})
}

func (s *Service) CanLeaveGrace(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID) (bool, error) {
	v, err := s.store.GetVersion(ctx, versionID)
	if err != nil {
		return false, err
	}
	if v.State != domain.StateGrace {
		return false, nil
	}
	leases, err := s.store.ListUsageLeases(ctx, scopeID, versionID, v.LeaseGeneration)
	if err != nil {
		return false, err
	}
	activeCount := 0
	now := time.Now()
	for _, l := range leases {
		if l.ExpiresAt.After(now) {
			activeCount++
		}
	}
	confirmations, _ := s.store.ListConfirmations(ctx, scopeID, versionID, v.LeaseGeneration)
	return activeCount == 0 || len(confirmations) > 0, nil
}
