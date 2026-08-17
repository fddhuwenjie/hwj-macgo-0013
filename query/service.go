package query

import (
	"context"
	"fmt"
	"sort"
	"time"

	"keyrotation/domain"
)

type Service struct {
	store domain.Store
}

func NewService(store domain.Store) *Service {
	return &Service{store: store}
}

type TodoItem struct {
	ScopeID       domain.ScopeID    `json:"scope_id"`
	VersionID     domain.VersionID  `json:"version_id"`
	State         domain.VersionState `json:"state"`
	DueAt         time.Time         `json:"due_at"`
	RiskLevel     string            `json:"risk_level"`
	ImpactScope   domain.ScopeID    `json:"impact_scope"`
	ConfirmGap    int               `json:"confirm_gap"`
	SortKey       string            `json:"sort_key"`
}

type TodoSummary struct {
	Items []TodoItem `json:"items"`
}

func (s *Service) ListScopes(ctx context.Context) ([]domain.Scope, error) {
	return s.store.ListScopes(ctx)
}

func (s *Service) ListKeys(ctx context.Context) ([]domain.KeyMetadata, error) {
	scopes, err := s.store.ListScopes(ctx)
	if err != nil {
		return nil, err
	}
	var result []domain.KeyMetadata
	for _, sc := range scopes {
		keys, err := s.store.ListKeys(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, keys...)
	}
	return result, nil
}

func (s *Service) ListVersions(ctx context.Context) ([]domain.KeyVersion, error) {
	scopes, err := s.store.ListScopes(ctx)
	if err != nil {
		return nil, err
	}
	var result []domain.KeyVersion
	for _, sc := range scopes {
		versions, err := s.store.ListVersions(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, versions...)
	}
	return result, nil
}

func (s *Service) TodoSummary(ctx context.Context) ([]TodoItem, error) {
	versions, err := s.ListVersions(ctx)
	if err != nil {
		return nil, err
	}
	var items []TodoItem
	now := time.Now()
	for _, v := range versions {
		if v.State == domain.StateArchived {
			continue
		}
		risk := "low"
		if v.EnabledUntil != nil && v.EnabledUntil.Before(now.Add(24*time.Hour)) {
			risk = "high"
		} else if v.State == domain.StateGrace {
			risk = "medium"
		}
		confirmGap := 0
		if v.State == domain.StateGrace {
			confirmations, _ := s.store.ListConfirmations(ctx, v.ScopeID, v.ID, v.LeaseGeneration)
			if len(confirmations) == 0 {
				confirmGap = 1
			}
		}
		due := time.Time{}
		if v.EnabledUntil != nil {
			due = *v.EnabledUntil
		}
		items = append(items, TodoItem{
			ScopeID:     v.ScopeID,
			VersionID:   v.ID,
			State:       v.State,
			DueAt:       due,
			RiskLevel:   risk,
			ImpactScope: v.ScopeID,
			ConfirmGap:  confirmGap,
			SortKey:     fmt.Sprintf("%s|%s|%s|%s", due.Format(time.RFC3339), v.ScopeID, v.State, v.ID),
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].DueAt.IsZero() && !items[j].DueAt.IsZero() {
			return false
		}
		if !items[i].DueAt.IsZero() && items[j].DueAt.IsZero() {
			return true
		}
		if !items[i].DueAt.Equal(items[j].DueAt) {
			return items[i].DueAt.Before(items[j].DueAt)
		}
		if items[i].ImpactScope != items[j].ImpactScope {
			return items[i].ImpactScope < items[j].ImpactScope
		}
		return items[i].State < items[j].State
	})
	return items, nil
}
