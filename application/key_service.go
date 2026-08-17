package application

import (
	"context"

	"keyrotation/domain"
)

func (s *Service) RegisterKey(ctx context.Context, scopeID domain.ScopeID, keyID domain.KeyID, algorithm, purpose string) error {
	return s.withLock(func() error {
		if _, err := s.store.GetScope(ctx, scopeID); err != nil {
			return err
		}
		if _, err := s.store.GetKey(ctx, keyID); err == nil {
			return domain.ErrAlreadyExists
		} else if err != domain.ErrNotFound {
			return err
		}
		k := domain.KeyMetadata{
			ID:        keyID,
			ScopeID:   scopeID,
			Algorithm: algorithm,
			Purpose:   purpose,
			CreatedAt: s.now(),
			UpdatedAt: s.now(),
			Version:   1,
		}
		if err := s.store.CreateKey(ctx, k); err != nil {
			return err
		}
		s.auditEvent(ctx, "register", "key", string(keyID), algorithm+"/"+purpose)
		return nil
	})
}

func (s *Service) GetKey(ctx context.Context, id domain.KeyID) (domain.KeyMetadata, error) {
	k, err := s.store.GetKey(ctx, id)
	if err != nil {
		return domain.KeyMetadata{}, err
	}
	return k.DeepCopy(), nil
}
