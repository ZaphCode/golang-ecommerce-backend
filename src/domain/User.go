package domain

import (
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
}

//* Service

type UserService interface {
	base.ServiceCRUD[User]
	GetByEmail(email string) (*User, error)
	GetByCredentials(email, pass string) (*User, error)
	VerifyEmail(ID uuid.UUID) error
	UpdatePassword(ID uuid.UUID, pass string) error
}

//* Repository

type UserRepository interface {
	base.RepoCRUD[User]
	FindByField(field string, val any) (*User, error)
	UpdateField(ID uuid.UUID, field string, val any) error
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
