package application

import (
	"context"
	"fmt"
	"time"

	"keyrotation/domain"
)

func (s *Service) SwitchPrimary(ctx context.Context, scopeID domain.ScopeID, newVersionID domain.VersionID) error {
	return s.withLock(func() error {
		newVer, err := s.store.GetVersion(ctx, newVersionID)
		if err != nil {
			return err
		}
		if newVer.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if newVer.State != domain.StateCandidate {
			return domain.ErrInvalidTransition
		}

		versions, err := s.store.ListVersions(ctx, scopeID)
		if err != nil {
			return err
		}
		var oldPrimary *domain.KeyVersion
		hasGrace := false
		for i := range versions {
			if versions[i].State == domain.StatePrimary {
				oldPrimary = &versions[i]
				break
			}
			if versions[i].State == domain.StateGrace {
				hasGrace = true
			}
		}
		if oldPrimary == nil && hasGrace {
			return domain.ErrInvalidTransition
		}
		if oldPrimary != nil && oldPrimary.ID == newVersionID {
			return domain.ErrAlreadyExists
		}

		batch := domain.SwitchBatch{
			ID:              domain.BatchID(fmt.Sprintf("batch-%d", s.now().UnixNano())),
			ScopeID:         scopeID,
			OldVersionID:    "",
			NewVersionID:    newVersionID,
			Status:          domain.BatchPending,
			LeaseGeneration: 0,
			CreatedAt:       s.now(),
			Version:         1,
		}
		if oldPrimary != nil {
			batch.OldVersionID = oldPrimary.ID
			batch.LeaseGeneration = oldPrimary.LeaseGeneration + 1
		} else {
			batch.LeaseGeneration = 1
		}

		if err := s.store.CreateSwitchBatch(ctx, batch); err != nil {
			return err
		}

		err = s.store.WithTx(ctx, func(tx domain.Store) error {
			newVer.State = domain.StatePrimary
			newVer.StateChangedAt = s.now()
			newVer.LeaseGeneration = batch.LeaseGeneration
			newVer.UpdatedAt = s.now()
			newVer.Version++
			if err := tx.UpdateVersion(ctx, newVer); err != nil {
				return err
			}
			if oldPrimary != nil {
				oldVer := *oldPrimary
				oldVer.State = domain.StateGrace
				oldVer.StateChangedAt = s.now()
				oldVer.UpdatedAt = s.now()
				oldVer.Version++
				if err := tx.UpdateVersion(ctx, oldVer); err != nil {
					return err
				}
				win := domain.EnablementWindow{
					ID:           domain.WindowID(fmt.Sprintf("win-grace-%s", oldPrimary.ID)),
					KeyVersionID: oldPrimary.ID,
					StartsAt:     s.now(),
					EndsAt:       s.now().Add(time.Hour * 24 * 7),
					Allowed:      true,
					CreatedAt:    s.now(),
					Version:      1,
				}
				if err := tx.CreateEnablementWindow(ctx, win); err != nil {
					return err
				}
			}
			batch.Status = domain.BatchCommitted
			now := s.now()
			batch.CompletedAt = &now
			batch.Version++
			if err := tx.UpdateSwitchBatch(ctx, batch); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			// 事务已回滚：版本与宽限窗口均恢复原状。批次作为审计记录保留，
			// 明确标记为失败（而非已提交）。
			batch.Status = domain.BatchFailed
			now := s.now()
			batch.CompletedAt = &now
			batch.Version++
			_ = s.store.UpdateSwitchBatch(ctx, batch)
			return err
		}
		s.auditEvent(ctx, "switch", "version", string(newVersionID), "switch primary")
		return nil
	})
}
