package domain

import (
	"context"

	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

//* Model

type Product struct {
	base.Model
	Category     string   `json:"category"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Price        int64    `json:"price"`
	DiscountRate int64    `json:"discount_rate"`
	ImagesUrl    []string `json:"images_url"`
	Tags         []string `json:"tags"`
	Available    bool     `json:"available"`
}

//* Service

type ProductService interface {
	base.ServiceCRUD[Product]
	CalculateTotalPrice(ctx context.Context, ops []OrderProduct) (int64, error)
	GetLatestProds(ctx context.Context, lim ...int) ([]Product, error)
	GetByTags(ctx context.Context, tags ...string) ([]Product, error)
	GetByCategory(ctx context.Context, c string) ([]Product, error)
	SetAvailable(ctx context.Context, ID uuid.UUID, avl bool) error
}

//* Repository

type ProductRepository interface {
	base.RepoCRUD[Product]
	FindOrderBy(ctx context.Context, field string, ord string) ([]Product, error)
	FindWhere(ctx context.Context, field string, cond string, val any) ([]Product, error)
	UpdateField(ctx context.Context, ID uuid.UUID, field string, val any) error
}
