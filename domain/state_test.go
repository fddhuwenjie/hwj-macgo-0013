package domain

import "testing"

func TestStateTransitions(t *testing.T) {
	if !CanTransition(StateRegistered, StatePreEnabled) { t.Fatal("should allow") }
	if CanTransition(StateRevoked, StatePrimary) { t.Fatal("revoked must not transition to primary") }
	if err := ValidateTransition(StateArchived, StatePrimary); err == nil { t.Fatal("expected error") }
}
