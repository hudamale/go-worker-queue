package domain

import "errors"

var (
	ErrJobNotFound    = errors.New("job not found")
	ErrJobInvalid     = errors.New("invalid job")
	ErrJobAlreadyDead = errors.New("job exceeded retry limit")
	ErrQueueOperation = errors.New("queue operation failed")
)
