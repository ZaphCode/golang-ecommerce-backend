package domain

import (
	"errors"
	"time"
)

// Sentinel errors shared across layers. Wrap them with fmt.Errorf("...: %w", err)
// and check with errors.Is.
var (
	ErrNotFound        = errors.New("resource not found")
	ErrAlreadyExists   = errors.New("resource already exists")
	ErrConflict        = errors.New("conflict with the current state")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrTimeout         = errors.New("operation timed out")
	ErrInvalidCode     = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts")
)

// TooManyAttemptsError is ErrTooManyAttempts with how long until the client
// can try again. errors.Is(err, ErrTooManyAttempts) is true for it.
type TooManyAttemptsError struct {
	RetryAfter time.Duration
}

func (e *TooManyAttemptsError) Error() string { return ErrTooManyAttempts.Error() }

func (e *TooManyAttemptsError) Is(target error) bool { return target == ErrTooManyAttempts }
