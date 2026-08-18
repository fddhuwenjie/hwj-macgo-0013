package domain

import "time"

type KeyVersion struct {
	ID                 VersionID    `json:"id"`
	KeyID              KeyID        `json:"key_id"`
	ScopeID            ScopeID      `json:"scope_id"`
	State              VersionState `json:"state"`
	StateChangedAt     time.Time    `json:"state_changed_at"`
	EnabledFrom        *time.Time   `json:"enabled_from,omitempty"`
	EnabledUntil       *time.Time   `json:"enabled_until,omitempty"`
	LeaseGeneration    int64        `json:"lease_generation"`
	DataHash           string       `json:"data_hash"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
	Version            int64        `json:"version"`
}

func (v *KeyVersion) DeepCopy() KeyVersion {
	c := *v
	if v.EnabledFrom != nil {
		t := *v.EnabledFrom
		c.EnabledFrom = v.EnabledFrom
	}
	if v.EnabledUntil != nil {
		t := *v.EnabledUntil
		c.EnabledUntil = &t
	}
	return c
}

func NewKeyVersion(id VersionID, keyID KeyID, scopeID ScopeID) *KeyVersion {
	now := time.Now()
	return &KeyVersion{
		ID:              id,
		KeyID:           keyID,
		ScopeID:         scopeID,
		State:           StateRegistered,
		StateChangedAt:  now,
		LeaseGeneration: 0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}
