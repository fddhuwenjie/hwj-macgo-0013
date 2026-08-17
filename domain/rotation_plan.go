package domain

import "time"

type RotationPlan struct {
	ID                PlanID    `json:"id"`
	ScopeID           ScopeID   `json:"scope_id"`
	KeyID             KeyID     `json:"key_id"`
	TargetVersionID   VersionID `json:"target_version_id,omitempty"`
	Strategy          string    `json:"strategy"`
	DueAt             time.Time `json:"due_at"`
	Enabled           bool      `json:"enabled"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Version           int64     `json:"version"`
}

func (p *RotationPlan) DeepCopy() RotationPlan {
	c := *p
	return c
}
