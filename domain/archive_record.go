package domain

import "time"

type ArchiveRecord struct {
	ID          ArchiveID `json:"id"`
	ScopeID     ScopeID   `json:"scope_id"`
	VersionID   VersionID `json:"version_id"`
	ArchivedAt  time.Time `json:"archived_at"`
	Reason      string    `json:"reason"`
	Metadata    string    `json:"metadata"`
	CreatedAt   time.Time `json:"created_at"`
	Version     int64     `json:"version"`
}

func (a *ArchiveRecord) DeepCopy() ArchiveRecord {
	c := *a
	return c
}
