package domain

import "time"

type RevocationCredential struct {
	ID               RevocationCredentialID `json:"id"`
	ScopeID          ScopeID               `json:"scope_id"`
	VersionID        VersionID             `json:"version_id"`
	CredentialHash   string                `json:"credential_hash"`
	IssuedAt         time.Time             `json:"issued_at"`
	RevokedAt        *time.Time            `json:"revoked_at,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	Version          int64                 `json:"version"`
}

func (c *RevocationCredential) DeepCopy() RevocationCredential {
	copy := *c
	if c.RevokedAt != nil {
		t := *c.RevokedAt
		copy.RevokedAt = &t
	}
	return copy
}
