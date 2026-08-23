package domain

import "errors"

var (
	ErrNotFound        = errors.New("resource not found")
	ErrConflict        = errors.New("state conflict")
	ErrInvalid         = errors.New("invalid release plan")
	ErrAlreadyApplied  = errors.New("command already applied")
	ErrSnapshotCorrupt = errors.New("snapshot is corrupt")
	ErrSnapshotVersion = errors.New("unsupported snapshot version")
	ErrNoWork          = errors.New("no schedulable work")
	ErrPaused          = errors.New("release is paused")
	ErrBlocked         = errors.New("release is blocked")
)
