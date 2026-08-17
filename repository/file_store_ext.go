package repository

import (
	"context"

	"keyrotation/domain"
)

// 由于前面的文件未完全实现所有接口方法，此处补全其余实体方法。
// 本文件包含 RotationPlan, EnablementWindow, SwitchBatch, UsageLease,
// CompletionConfirmation, RevocationCredential, ArchiveRecord 的 CRUD。

func (s *FileStore) CreateRotationPlan(ctx context.Context, p domain.RotationPlan) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("rotation_plan", string(p.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "rotation_plan", string(p.ID), p)
}

func (s *FileStore) GetRotationPlan(ctx context.Context, id domain.PlanID) (domain.RotationPlan, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("rotation_plan", string(id)); ok {
		p := v.(domain.RotationPlan)
		return p.DeepCopy(), nil
	}
	return domain.RotationPlan{}, domain.ErrNotFound
}

func (s *FileStore) ListRotationPlans(ctx context.Context, scopeID domain.ScopeID) ([]domain.RotationPlan, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.RotationPlan
	for _, v := range s.data["rotation_plan"] {
		p := v.(domain.RotationPlan)
		if p.ScopeID == scopeID {
			res = append(res, p.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateRotationPlan(ctx context.Context, p domain.RotationPlan) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("rotation_plan", string(p.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "rotation_plan", string(p.ID), p)
}

func (s *FileStore) CreateEnablementWindow(ctx context.Context, w domain.EnablementWindow) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("enablement_window", string(w.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "enablement_window", string(w.ID), w)
}

func (s *FileStore) GetEnablementWindow(ctx context.Context, id domain.WindowID) (domain.EnablementWindow, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("enablement_window", string(id)); ok {
		w := v.(domain.EnablementWindow)
		return w.DeepCopy(), nil
	}
	return domain.EnablementWindow{}, domain.ErrNotFound
}

func (s *FileStore) ListEnablementWindows(ctx context.Context, versionID domain.VersionID) ([]domain.EnablementWindow, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.EnablementWindow
	for _, v := range s.data["enablement_window"] {
		w := v.(domain.EnablementWindow)
		if w.KeyVersionID == versionID {
			res = append(res, w.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateEnablementWindow(ctx context.Context, w domain.EnablementWindow) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("enablement_window", string(w.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "enablement_window", string(w.ID), w)
}

func (s *FileStore) CreateSwitchBatch(ctx context.Context, b domain.SwitchBatch) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("switch_batch", string(b.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "switch_batch", string(b.ID), b)
}

func (s *FileStore) GetSwitchBatch(ctx context.Context, id domain.BatchID) (domain.SwitchBatch, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("switch_batch", string(id)); ok {
		b := v.(domain.SwitchBatch)
		return b.DeepCopy(), nil
	}
	return domain.SwitchBatch{}, domain.ErrNotFound
}

func (s *FileStore) UpdateSwitchBatch(ctx context.Context, b domain.SwitchBatch) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("switch_batch", string(b.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "switch_batch", string(b.ID), b)
}

func (s *FileStore) CreateUsageLease(ctx context.Context, l domain.UsageLease) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("usage_lease", string(l.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "usage_lease", string(l.ID), l)
}

func (s *FileStore) GetUsageLease(ctx context.Context, id domain.LeaseID) (domain.UsageLease, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("usage_lease", string(id)); ok {
		l := v.(domain.UsageLease)
		return l.DeepCopy(), nil
	}
	return domain.UsageLease{}, domain.ErrNotFound
}

func (s *FileStore) ListUsageLeases(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, generation int64) ([]domain.UsageLease, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.UsageLease
	for _, v := range s.data["usage_lease"] {
		l := v.(domain.UsageLease)
		if l.ScopeID == scopeID && l.VersionID == versionID && l.LeaseGeneration == generation {
			res = append(res, l.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateUsageLease(ctx context.Context, l domain.UsageLease) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("usage_lease", string(l.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "usage_lease", string(l.ID), l)
}

func (s *FileStore) CreateConfirmation(ctx context.Context, c domain.CompletionConfirmation) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("confirmation", string(c.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "confirmation", string(c.ID), c)
}

func (s *FileStore) GetConfirmation(ctx context.Context, id domain.ConfirmationID) (domain.CompletionConfirmation, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("confirmation", string(id)); ok {
		c := v.(domain.CompletionConfirmation)
		return c.DeepCopy(), nil
	}
	return domain.CompletionConfirmation{}, domain.ErrNotFound
}

func (s *FileStore) ListConfirmations(ctx context.Context, scopeID domain.ScopeID, versionID domain.VersionID, generation int64) ([]domain.CompletionConfirmation, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.CompletionConfirmation
	for _, v := range s.data["confirmation"] {
		c := v.(domain.CompletionConfirmation)
		if c.ScopeID == scopeID && c.VersionID == versionID && c.LeaseGeneration == generation {
			res = append(res, c.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateConfirmation(ctx context.Context, c domain.CompletionConfirmation) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("confirmation", string(c.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "confirmation", string(c.ID), c)
}

func (s *FileStore) CreateRevocationCredential(ctx context.Context, c domain.RevocationCredential) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("revocation_credential", string(c.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "revocation_credential", string(c.ID), c)
}

func (s *FileStore) GetRevocationCredential(ctx context.Context, id domain.RevocationCredentialID) (domain.RevocationCredential, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("revocation_credential", string(id)); ok {
		c := v.(domain.RevocationCredential)
		return c.DeepCopy(), nil
	}
	return domain.RevocationCredential{}, domain.ErrNotFound
}

func (s *FileStore) ListRevocationCredentials(ctx context.Context, versionID domain.VersionID) ([]domain.RevocationCredential, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.RevocationCredential
	for _, v := range s.data["revocation_credential"] {
		c := v.(domain.RevocationCredential)
		if c.VersionID == versionID {
			res = append(res, c.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateRevocationCredential(ctx context.Context, c domain.RevocationCredential) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("revocation_credential", string(c.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "revocation_credential", string(c.ID), c)
}

func (s *FileStore) CreateArchiveRecord(ctx context.Context, a domain.ArchiveRecord) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("archive_record", string(a.ID)); exists {
		return domain.ErrAlreadyExists
	}
	return s.persist(ctx, "archive_record", string(a.ID), a)
}

func (s *FileStore) GetArchiveRecord(ctx context.Context, id domain.ArchiveID) (domain.ArchiveRecord, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	if v, ok := s.get("archive_record", string(id)); ok {
		a := v.(domain.ArchiveRecord)
		return a.DeepCopy(), nil
	}
	return domain.ArchiveRecord{}, domain.ErrNotFound
}

func (s *FileStore) ListArchiveRecords(ctx context.Context, scopeID domain.ScopeID) ([]domain.ArchiveRecord, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var res []domain.ArchiveRecord
	for _, v := range s.data["archive_record"] {
		a := v.(domain.ArchiveRecord)
		if a.ScopeID == scopeID {
			res = append(res, a.DeepCopy())
		}
	}
	return res, nil
}

func (s *FileStore) UpdateArchiveRecord(ctx context.Context, a domain.ArchiveRecord) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, exists := s.get("archive_record", string(a.ID)); !exists {
		return domain.ErrNotFound
	}
	return s.persist(ctx, "archive_record", string(a.ID), a)
}
