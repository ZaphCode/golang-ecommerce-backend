package domain

import (
	"context"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

// * Model

type User struct {
	base.Model
	CustomerID    string `json:"customer_id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	Password      string `json:"password,omitempty"`
	VerifiedEmail bool   `json:"verified_email"`
	ImageUrl      string `json:"image_url"`
	Age           uint16 `json:"age"`

	// Sign in attempts in the current window (see LoginMaxAttempts).
	// Internal: never sent to the client.
	LoginAttempts      int       `json:"-"`
	LoginAttemptsSince time.Time `json:"-"` // start of the window
}

//* Rules

const (
	LoginMaxAttempts    = 5               // sign in attempts allowed per account...
	LoginAttemptsWindow = 5 * time.Minute // ...in a window that starts with the first one
)

//* Service

type UserService interface {
	base.ServiceCRUD[User]
	GetByEmail(ctx context.Context, email string) (*User, error)
	// GetByCredentials returns the user if the password is right. Each call
	// counts as a sign in attempt: when the account used all of them it
	// returns a *TooManyAttemptsError without checking the password.
	GetByCredentials(ctx context.Context, email, pass string) (*User, error)
	VerifyEmail(ctx context.Context, ID uuid.UUID) error
	UpdatePassword(ctx context.Context, ID uuid.UUID, pass string) error
}

//* Repository

type UserRepository interface {
	base.RepoCRUD[User]
	FindByField(ctx context.Context, field string, val any) (*User, error)
	UpdateField(ctx context.Context, ID uuid.UUID, field string, val any) error
	// Modify reads the user ID, applies fn to it and saves the result
	// atomically: concurrent calls never overwrite each other's changes.
	// If fn returns an error nothing is saved.
	Modify(ctx context.Context, ID uuid.UUID, fn func(u *User) error) error
}

//* Roles

const (
	UserRole      = "user"
	ModeratorRole = "moderator"
	AdminRole     = "admin"
)

func GetUserRoles() []string {
	return []string{UserRole, ModeratorRole, AdminRole}
}
