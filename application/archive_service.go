package application

import (
	"context"

	"keyrotation/domain"
)

func (s *Service) ArchiveVersion(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, reason string) error {
	return s.withLock(func() error {
		v, err := s.store.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
		if v.ScopeID != scopeID {
			return domain.ErrScopeNotFound
		}
		if err := domain.ValidateTransition(v.State, domain.StateArchived); err != nil {
			return err
		}
		v.State = domain.StateArchived
		v.StateChangedAt = s.now()
		v.UpdatedAt = s.now()
		v.Version++
		if err := s.store.UpdateVersion(ctx, v); err != nil {
			return err
		}
		archive := domain.ArchiveRecord{
			ID:         domain.ArchiveID("archive-" + string(versionID)),
			ScopeID:    scopeID,
			VersionID:  versionID,
			ArchivedAt: s.now(),
			Reason:     reason,
			CreatedAt:  s.now(),
			Version:    1,
		}
		if err := s.store.CreateArchiveRecord(ctx, archive); err != nil {
			return err
		}
		s.auditEvent(ctx, "archive", "version", string(versionID), reason)
		return nil
	})
}
