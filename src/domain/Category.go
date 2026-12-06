package domain

import (
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

//* Model

type Category struct {
	base.Model
	Name string `json:"name"`
}

//* Service

type CategoryService interface {
	Create(c *Category) error
	GetByID(ID uuid.UUID) (*Category, error)
	GetByName(n string) (*Category, error)
	GetAll() ([]Category, error)
	Delete(ID uuid.UUID) error
}

//* Repository

type CategoryRepository interface {
	base.RepoCRUD[Category]
	FindByField(f string, v any) (*Category, error)
}
