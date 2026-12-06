package domain

import (
	"context"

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
	Create(ctx context.Context, c *Category) error
	GetByID(ctx context.Context, ID uuid.UUID) (*Category, error)
	GetByName(ctx context.Context, n string) (*Category, error)
	GetAll(ctx context.Context) ([]Category, error)
	Delete(ctx context.Context, ID uuid.UUID) error
}

//* Repository

type CategoryRepository interface {
	base.RepoCRUD[Category]
	FindByField(ctx context.Context, f string, v any) (*Category, error)
}
