package domain

import (
	"context"
	"time"
)

type Store interface {
	// Scope operations
	CreateScope(ctx context.Context, s Scope) error
	GetScope(ctx context.Context, id ScopeID) (Scope, error)
	ListScopes(ctx context.Context) ([]Scope, error)
	UpdateScope(ctx context.Context, s Scope) error

	// Key metadata operations
	CreateKey(ctx context.Context, k KeyMetadata) error
	GetKey(ctx context.Context, id KeyID) (KeyMetadata, error)
	ListKeys(ctx context.Context, scopeID ScopeID) ([]KeyMetadata, error)
	UpdateKey(ctx context.Context, k KeyMetadata) error

	// Key version operations
	CreateVersion(ctx context.Context, v KeyVersion) error
	GetVersion(ctx context.Context, id VersionID) (KeyVersion, error)
	ListVersions(ctx context.Context, scopeID ScopeID) ([]KeyVersion, error)
	UpdateVersion(ctx context.Context, v KeyVersion) error

	// Rotation plan operations
	CreateRotationPlan(ctx context.Context, p RotationPlan) error
	GetRotationPlan(ctx context.Context, id PlanID) (RotationPlan, error)
	ListRotationPlans(ctx context.Context, scopeID ScopeID) ([]RotationPlan, error)
	UpdateRotationPlan(ctx context.Context, p RotationPlan) error

	// Enablement window operations
	CreateEnablementWindow(ctx context.Context, w EnablementWindow) error
	GetEnablementWindow(ctx context.Context, id WindowID) (EnablementWindow, error)
	ListEnablementWindows(ctx context.Context, versionID VersionID) ([]EnablementWindow, error)
	UpdateEnablementWindow(ctx context.Context, w EnablementWindow) error

	// Switch batch operations
	CreateSwitchBatch(ctx context.Context, b SwitchBatch) error
	GetSwitchBatch(ctx context.Context, id BatchID) (SwitchBatch, error)
	UpdateSwitchBatch(ctx context.Context, b SwitchBatch) error

	// Usage lease operations
	CreateUsageLease(ctx context.Context, l UsageLease) error
	GetUsageLease(ctx context.Context, id LeaseID) (UsageLease, error)
	ListUsageLeases(ctx context.Context, scopeID ScopeID, versionID VersionID, generation int64) ([]UsageLease, error)
	UpdateUsageLease(ctx context.Context, l UsageLease) error

	// Completion confirmation operations
	CreateConfirmation(ctx context.Context, c CompletionConfirmation) error
	GetConfirmation(ctx context.Context, id ConfirmationID) (CompletionConfirmation, error)
	ListConfirmations(ctx context.Context, scopeID ScopeID, versionID VersionID, generation int64) ([]CompletionConfirmation, error)
	UpdateConfirmation(ctx context.Context, c CompletionConfirmation) error

	// Revocation credential operations
	CreateRevocationCredential(ctx context.Context, c RevocationCredential) error
	GetRevocationCredential(ctx context.Context, id RevocationCredentialID) (RevocationCredential, error)
	ListRevocationCredentials(ctx context.Context, versionID VersionID) ([]RevocationCredential, error)
	UpdateRevocationCredential(ctx context.Context, c RevocationCredential) error

	// Archive record operations
	CreateArchiveRecord(ctx context.Context, a ArchiveRecord) error
	GetArchiveRecord(ctx context.Context, id ArchiveID) (ArchiveRecord, error)
	ListArchiveRecords(ctx context.Context, scopeID ScopeID) ([]ArchiveRecord, error)
	UpdateArchiveRecord(ctx context.Context, a ArchiveRecord) error

	// Transaction support
	WithTx(ctx context.Context, fn func(tx Store) error) error

	// Snapshot and journal
	Snapshot(ctx context.Context) ([]byte, error)
	RestoreSnapshot(ctx context.Context, data []byte) error
	AppendJournal(ctx context.Context, entry JournalEntry) error
	LoadJournal(ctx context.Context) ([]JournalEntry, error)
	TruncateJournal(ctx context.Context, offset int64) error
	Close() error
}

type JournalEntry struct {
	Sequence  int64     `json:"sequence"`
	Timestamp time.Time `json:"timestamp"`
	Operation string    `json:"operation"`
	Entity    string    `json:"entity"`
	EntityID  string    `json:"entity_id"`
	Data      []byte    `json:"data"`
	Checksum  uint32    `json:"checksum"`
}
