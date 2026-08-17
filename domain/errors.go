package domain

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrAlreadyExists      = errors.New("already exists")
	ErrInvalidTransition  = errors.New("invalid state transition")
	ErrPrimaryExists      = errors.New("primary version already exists in scope")
	ErrRevokedImmutable   = errors.New("revoked version is immutable")
	ErrSwitchConflict     = errors.New("switch conflict")
	ErrLeaseGeneration    = errors.New("lease generation mismatch")
	ErrGraceConditions    = errors.New("grace conditions not met")
	ErrInvalidAction      = errors.New("invalid action")
	ErrContextCancelled   = errors.New("context cancelled")
	ErrChecksumMismatch   = errors.New("checksum mismatch")
	ErrCorruptJournal     = errors.New("corrupt journal entry")
	ErrPartialFailure     = errors.New("partial failure")
	ErrNotSupported       = errors.New("not supported")
	ErrVersionNotFound    = errors.New("version not found")
	ErrScopeNotFound      = errors.New("scope not found")
	ErrKeyNotFound        = errors.New("key not found")
)
