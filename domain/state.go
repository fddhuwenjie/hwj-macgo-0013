package domain

import "fmt"

type VersionState string

const (
	StateRegistered   VersionState = "Registered"
	StatePreEnabled   VersionState = "PreEnabled"
	StateCandidate    VersionState = "Candidate"
	StatePrimary      VersionState = "Primary"
	StateGrace        VersionState = "Grace"
	StateRevoked      VersionState = "Revoked"
	StateArchived     VersionState = "Archived"
)

var validTransitions = map[VersionState][]VersionState{
	StateRegistered: {StatePreEnabled, StateRevoked},
	StatePreEnabled: {StateCandidate, StateRevoked, StateArchived},
	StateCandidate:  {StatePrimary, StateRevoked},
	StatePrimary:    {StateGrace, StateRevoked},
	StateGrace:      {StateRevoked, StateArchived},
	StateRevoked:    {StateArchived},
	StateArchived:   {},
}

func CanTransition(from, to VersionState) bool {
	for _, s := range validTransitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

func ValidateTransition(from, to VersionState) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
	}
	return nil
}
