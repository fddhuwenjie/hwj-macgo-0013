package domain

import "time"

type KeyMetadata struct {
	ID          KeyID    `json:"id"`
	ScopeID     ScopeID  `json:"scope_id"`
	Algorithm   string   `json:"algorithm"`
	Purpose     string   `json:"purpose"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Version     int64    `json:"version"`
}

func (k *KeyMetadata) DeepCopy() KeyMetadata {
	c := *k
	return c
}
