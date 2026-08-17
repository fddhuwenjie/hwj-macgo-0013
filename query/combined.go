package query

import (
	"context"
)

type CombinedFilter struct {
	RiskLevel   string
	ImpactScope string
	ConfirmGap  int
}

func (s *Service) CombinedTodo(ctx context.Context, filter CombinedFilter) ([]TodoItem, error) {
	items, err := s.TodoSummary(ctx)
	if err != nil {
		return nil, err
	}
	var res []TodoItem
	for _, item := range items {
		if filter.RiskLevel != "" && item.RiskLevel != filter.RiskLevel {
			continue
		}
		if filter.ImpactScope != "" && string(item.ImpactScope) != filter.ImpactScope {
			continue
		}
		if filter.ConfirmGap > 0 && item.ConfirmGap < filter.ConfirmGap {
			continue
		}
		res = append(res, item)
	}
	return res, nil
}
