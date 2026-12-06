package domain

import (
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
	Create(addr *Address) error
	GetAll() ([]Address, error)
	GetByID(addrID uuid.UUID) (*Address, error)
	Update(addrID, usrID uuid.UUID, uf base.UpdateFields) error
	Delete(addrID, usrID uuid.UUID) error
	GetAllByUserID(usrID uuid.UUID) ([]Address, error)
}

//* Repository

type AddressRepository interface {
	base.RepoCRUD[Address]
	FindWhere(fld, cond string, val interface{}) ([]Address, error)
}
