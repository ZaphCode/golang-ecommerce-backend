package domain

import (
	"context"

	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

//* Model

type Address struct {
	base.Model
	UserID     uuid.UUID `json:"user_id"`
	Name       string    `json:"name"`
	City       string    `json:"city"`
	Country    string    `json:"country"`
	PostalCode string    `json:"postal_code"`
	Line1      string    `json:"line1"`
	Line2      string    `json:"line2"`
	State      string    `json:"state"`
}

//* Service

type AddressService interface {
	Create(ctx context.Context, addr *Address) error
	GetAll(ctx context.Context) ([]Address, error)
	GetByID(ctx context.Context, addrID uuid.UUID) (*Address, error)
	Update(ctx context.Context, addrID, usrID uuid.UUID, uf base.UpdateFields) error
	Delete(ctx context.Context, addrID, usrID uuid.UUID) error
	GetAllByUserID(ctx context.Context, usrID uuid.UUID) ([]Address, error)
}

//* Repository

type AddressRepository interface {
	base.RepoCRUD[Address]
	FindWhere(ctx context.Context, fld, cond string, val interface{}) ([]Address, error)
}
