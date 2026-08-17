package domain

import "time"

type EnablementWindow struct {
	ID          WindowID  `json:"id"`
	KeyVersionID VersionID `json:"key_version_id"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Allowed     bool      `json:"allowed"`
	CreatedAt   time.Time `json:"created_at"`
	Version     int64     `json:"version"`
}

func (w *EnablementWindow) DeepCopy() EnablementWindow {
	c := *w
	return c
}
