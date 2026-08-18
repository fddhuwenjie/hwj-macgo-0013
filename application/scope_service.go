package application

import (
	"context"

	"keyrotation/domain"
)

func (s *Service) RegisterScope(ctx context.Context, id domain.ScopeID, name string) error {
	return s.withLock(func() error {
		if _, err := s.store.GetScope(ctx, id); err == nil {
			return s.wrapErr(domain.ErrAlreadyExists, "register scope")
		} else if err != domain.ErrNotFound {
			return err
		}
		scope := domain.Scope{
			ID:        id,
			Name:      name,
			CreatedAt: s.now(),
			UpdatedAt: s.now(),
			Version:   1,
		}
		if err := s.store.CreateScope(ctx, scope); err != nil {
			return err
		}
		s.auditEvent(ctx, "register", "scope", string(id), name)
		return nil
	})
}

func (s *Service) GetScope(ctx context.Context, id domain.ScopeID) (domain.Scope, error) {
	scope, err := s.store.GetScope(ctx, id)
	if err != nil {
		return domain.Scope{}, err
	}
	return scope.DeepCopy(), nil
}

func (s *Service) UpdateScope(ctx context.Context, scope domain.Scope) error {
	return s.withLock(func() error {
		existing, err := s.store.GetScope(ctx, scope.ID)
		if err != nil {
			return err
		}
		if existing.Version != scope.Version {
			return domain.ErrSwitchConflict
		}
		scope.UpdatedAt = s.now()
		scope.Version++
		return s.store.UpdateScope(ctx, scope)
	})
}
