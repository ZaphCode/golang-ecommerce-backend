package base

import (
	"context"

	"github.com/google/uuid"
)

type ServiceCRUD[T Modelable] interface {
	Create(ctx context.Context, m *T) error
	GetAll(ctx context.Context) ([]T, error)
	GetByID(ctx context.Context, ID uuid.UUID) (*T, error)
	Update(ctx context.Context, ID uuid.UUID, uf UpdateFields) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type RepoCRUD[T Modelable] interface {
	Save(ctx context.Context, m *T) error
	Find(ctx context.Context) ([]T, error)
	FindByID(ctx context.Context, ID uuid.UUID) (*T, error)
	Update(ctx context.Context, ID uuid.UUID, uf UpdateFields) error
	Remove(ctx context.Context, ID uuid.UUID) error
}
