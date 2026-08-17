package domain

import "time"

type BatchStatus string

const (
	BatchPending    BatchStatus = "Pending"
	BatchCommitted  BatchStatus = "Committed"
	BatchFailed     BatchStatus = "Failed"
	BatchRolledBack BatchStatus = "RolledBack"
)

type SwitchBatch struct {
	ID              BatchID     `json:"id"`
	ScopeID         ScopeID     `json:"scope_id"`
	OldVersionID    VersionID   `json:"old_version_id"`
	NewVersionID    VersionID   `json:"new_version_id"`
	Status          BatchStatus `json:"status"`
	LeaseGeneration int64       `json:"lease_generation"`
	CreatedAt       time.Time   `json:"created_at"`
	CompletedAt     *time.Time  `json:"completed_at,omitempty"`
	Version         int64       `json:"version"`
}

func (b *SwitchBatch) DeepCopy() SwitchBatch {
	c := *b
	if b.CompletedAt != nil {
		t := *b.CompletedAt
		c.CompletedAt = &t
	}
	return c
}
