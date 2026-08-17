package domain

import "time"

type ConfirmationStatus string

const (
	ConfirmationActive   ConfirmationStatus = "Active"
	ConfirmationStale    ConfirmationStatus = "Stale"
	ConfirmationRevoked  ConfirmationStatus = "Revoked"
)

type CompletionConfirmation struct {
	ID              ConfirmationID     `json:"id"`
	ScopeID         ScopeID            `json:"scope_id"`
	VersionID       VersionID          `json:"version_id"`
	LeaseGeneration int64              `json:"lease_generation"`
	ConfirmedBy     string             `json:"confirmed_by"`
	ConfirmedAt     time.Time          `json:"confirmed_at"`
	Status          ConfirmationStatus `json:"status"`
	SignerID        string             `json:"signer_id"`
	CreatedAt       time.Time          `json:"created_at"`
	Version         int64              `json:"version"`
}

func (c *CompletionConfirmation) DeepCopy() CompletionConfirmation {
	copy := *c
	return copy
}
