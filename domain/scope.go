package domain

import "time"

type Scope struct {
	ID          ScopeID  `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Version     int64    `json:"version"`
}

func (s *Scope) DeepCopy() Scope {
	c := *s
	return c
}
