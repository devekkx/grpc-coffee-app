package store

import "errors"

var (
	ErrNotFound       = errors.New("record not found")
	ErrAlreadyCancelled = errors.New("order already cancelled")
	ErrDuplicateID    = errors.New("duplicate record ID")
)
