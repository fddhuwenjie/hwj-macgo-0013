package domain

import "time"

type UsageLease struct {
	ID              LeaseID   `json:"id"`
	ScopeID         ScopeID   `json:"scope_id"`
	VersionID       VersionID `json:"version_id"`
	LeaseGeneration int64     `json:"lease_generation"`
	HolderID        string    `json:"holder_id"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
	Version         int64     `json:"version"`
}

func (l *UsageLease) DeepCopy() UsageLease {
	c := *l
	return c
}
