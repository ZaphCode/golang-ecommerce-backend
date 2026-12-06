package base

import "github.com/google/uuid"

type ServiceCRUD[T Modelable] interface {
	Create(m *T) error
	GetAll() ([]T, error)
	GetByID(ID uuid.UUID) (*T, error)
	Update(ID uuid.UUID, uf UpdateFields) error
	Delete(ID uuid.UUID) error
}

type RepoCRUD[T Modelable] interface {
	Save(m *T) error
	Find() ([]T, error)
	FindByID(ID uuid.UUID) (*T, error)
	Update(ID uuid.UUID, uf UpdateFields) error
	Remove(ID uuid.UUID) error
}
