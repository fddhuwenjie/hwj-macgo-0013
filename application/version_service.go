package application

import (
	"context"
	"time"

	"keyrotation/domain"
)

func (s *Service) RegisterVersion(ctx context.Context, scopeID domain.ScopeID, keyID domain.KeyID, versionID domain.VersionID) error {
	return s.withLock(func() error {
		if _, err := s.store.GetScope(ctx, scopeID); err != nil {
			return err
		}
		if _, err := s.store.GetKey(ctx, keyID); err != nil {
			return err
		}
		if _, err := s.store.GetVersion(ctx, versionID); err == nil {
			return domain.ErrAlreadyExists
		} else if err != domain.ErrNotFound {
			return err
		}
		v := domain.NewKeyVersion(versionID, keyID, scopeID)
		if err := s.store.CreateVersion(ctx, *v); err != nil {
			return err
		}
		s.auditEvent(ctx, "register", "version", string(versionID), "registered")
		return nil
	})
}

func (s *Service) PreEnableVersion(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, start, end time.Time) error {
	return s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if err := domain.ValidateTransition(v.State, domain.StatePreEnabled); err != nil {
			return err
		}
		if !start.Before(end) {
			return domain.ErrInvalidAction
		}
		v.State = domain.StatePreEnabled
		v.StateChangedAt = s.now()
		v.EnabledFrom = &start
		v.EnabledUntil = &end
		v.UpdatedAt = s.now()
		v.Version++
		if err := s.store.UpdateVersion(ctx, v); err != nil {
			return err
		}
		// 创建启用窗口
		win := domain.EnablementWindow{
			ID:          domain.WindowID("win-" + string(versionID)),
			KeyVersionID: versionID,
			StartsAt:    start,
			EndsAt:      end,
			Allowed:     true,
			CreatedAt:   s.now(),
			Version:     1,
		}
		if err := s.store.CreateEnablementWindow(ctx, win); err != nil {
			return err
		}
		s.auditEvent(ctx, "preenable", "version", string(versionID), "pre-enabled")
		return nil
	})
}

func (s *Service) PromoteToCandidate(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID) error {
	return s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if err := domain.ValidateTransition(v.State, domain.StateCandidate); err != nil {
			return err
		}
		v.State = domain.StateCandidate
		v.StateChangedAt = s.now()
		v.UpdatedAt = s.now()
		v.Version++
		if err := s.store.UpdateVersion(ctx, v); err != nil {
			return err
		}
		s.auditEvent(ctx, "candidate", "version", string(versionID), "promoted to candidate")
		return nil
	})
}
