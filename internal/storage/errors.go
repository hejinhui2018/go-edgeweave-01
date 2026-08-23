package storage

import "errors"

var (
	ErrCorrupt = errors.New("storage snapshot is corrupt")
	ErrVersion = errors.New("storage snapshot version is unsupported")
)
