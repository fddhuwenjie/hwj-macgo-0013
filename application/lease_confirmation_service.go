package application

import (
	"context"
	"fmt"
	"time"

	"keyrotation/domain"
)

func (s *Service) CreateUsageLease(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, holderID string, duration time.Duration) (domain.UsageLease, error) {
	var lease domain.UsageLease
	err := s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if v.State != domain.StatePrimary && v.State != domain.StateGrace {
			return domain.ErrInvalidTransition
		}
		now := s.now()
		lease = domain.UsageLease{
			ID:              domain.LeaseID(fmt.Sprintf("lease-%d", now.UnixNano())),
			ScopeID:         scopeID,
			VersionID:       versionID,
			LeaseGeneration: v.LeaseGeneration - 1,
			HolderID:        holderID,
			ExpiresAt:       now.Add(duration),
			CreatedAt:       now,
			Version:         1,
		}
		return s.store.CreateUsageLease(ctx, lease)
	})
	if err != nil {
		return domain.UsageLease{}, err
	}
	return lease.DeepCopy(), nil
}

func (s *Service) ConfirmCompletion(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, leaseGeneration int64, confirmedBy string) (domain.CompletionConfirmation, error) {
	var conf domain.CompletionConfirmation
	err := s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if v.LeaseGeneration != leaseGeneration {
			return domain.ErrLeaseGeneration
		}
		confs, err := s.store.ListConfirmations(ctx, scopeID, versionID, leaseGeneration)
		if err != nil {
			return err
		}
		if len(confs) > 0 {
			conf = confs[0]
			conf.Status = domain.ConfirmationStale
			conf.Version++
			return s.store.UpdateConfirmation(ctx, conf)
		}
		now := s.now()
		conf = domain.CompletionConfirmation{
			ID:              domain.ConfirmationID(fmt.Sprintf("conf-%d", now.UnixNano())),
			ScopeID:         scopeID,
			VersionID:       versionID,
			LeaseGeneration: leaseGeneration,
			ConfirmedBy:     confirmedBy,
			ConfirmedAt:     now,
			Status:          domain.ConfirmationActive,
			SignerID:        confirmedBy,
			CreatedAt:       now,
			Version:         1,
		}
		return s.store.CreateConfirmation(ctx, conf)
	})
	if err != nil {
		return domain.CompletionConfirmation{}, err
	}
	return conf.DeepCopy(), nil
}
