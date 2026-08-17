package domain

import "time"

type SnapshotHeader struct {
	Version   int       `json:"version"`
	Length    int64     `json:"length"`
	Checksum  uint32    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
}
