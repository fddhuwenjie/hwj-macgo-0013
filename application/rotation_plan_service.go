package application

import (
	"context"
	"fmt"
	"time"

	"keyrotation/domain"
)

func (s *Service) CreateRotationPlan(ctx context.Context, scopeID domain.ScopeID, keyID domain.KeyID, dueAt time.Time, strategy string) error {
	return s.withLock(func() error {
		if _, err := s.store.GetScope(ctx, scopeID); err != nil {
			return err
		}
		if _, err := s.store.GetKey(ctx, keyID); err != nil {
			return err
		}
		plan := domain.RotationPlan{
			ID:        domain.PlanID(fmt.Sprintf("plan-%d", s.now().UnixNano())),
			ScopeID:   scopeID,
			KeyID:     keyID,
			Strategy:  strategy,
			DueAt:     dueAt,
			Enabled:   true,
			CreatedAt: s.now(),
			UpdatedAt: s.now(),
			Version:   1,
		}
		return s.store.CreateRotationPlan(ctx, plan)
	})
}

func (s *Service) ListRotationPlans(ctx context.Context, scopeID domain.ScopeID) ([]domain.RotationPlan, error) {
	plans, err := s.store.ListRotationPlans(ctx, scopeID)
	if err != nil {
		return nil, err
	}
	result := make([]domain.RotationPlan, len(plans))
	for i, p := range plans {
		result[i] = p.DeepCopy()
	}
	return result, nil
}
