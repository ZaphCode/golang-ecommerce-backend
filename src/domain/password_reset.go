package domain

import (
	"context"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

// * Model

// PasswordReset is a pending "forgot password" request.
// Its ID is the ID of the user, so each user has at most one active code.
// Only the HMAC of the code is stored, never the code itself.
type PasswordReset struct {
	base.Model
	CodeHash  string    `json:"code_hash"`
	ExpiresAt time.Time `json:"expires_at"` // time.Time so a Firestore TTL policy can use it
	Attempts  int       `json:"attempts"`
}

func (r PasswordReset) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

// * Rules

const (
	ResetCodeLength      = 6
	ResetCodeTTL         = 15 * time.Minute
	ResetCodeMaxAttempts = 5
	ResetCodeCooldown    = time.Minute // min time between two emails for the same user
)

// * Service

type PasswordResetService interface {
	// RequestReset emails a new code to the user. It returns nil when the
	// email isn't registered or a code was sent less than ResetCodeCooldown
	// ago, so callers can't tell which emails exist.
	RequestReset(ctx context.Context, email string) error
	// ResetPassword sets a new password if code is valid. It returns
	// ErrInvalidCode or ErrTooManyAttempts when it isn't.
	ResetPassword(ctx context.Context, email, code, newPassword string) error
}

// * Repository

type PasswordResetRepository interface {
	base.RepoCRUD[PasswordReset]
	// IncrementAttempts adds 1 to the attempts of the reset ID atomically and
	// returns the new value. Concurrent calls always get different values.
	// It returns ErrNotFound when the reset doesn't exist.
	IncrementAttempts(ctx context.Context, ID uuid.UUID) (int, error)
}
