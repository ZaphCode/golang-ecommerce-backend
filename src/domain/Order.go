package domain

import (
	"context"

	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
)

//* Model

type Order struct {
	base.Model
	UserID    uuid.UUID      `json:"user_id"`
	AddressID uuid.UUID      `json:"address_id"`
	PaymentID string         `json:"payment_id"`
	Amount    int64          `json:"amount"`
	Status    string         `json:"status"`
	Paid      bool           `json:"paid"`
	Products  []OrderProduct `json:"products"`
}

type OrderProduct struct {
	ID       uuid.UUID `json:"product_id"`
	Quantity uint      `json:"quantity"`
}

// DetailedOrder is an Order with its address and products fully loaded.
// Products shadows Order.Products: each item keeps the ordered quantity.
type DetailedOrder struct {
	Order
	Address  Address                `json:"address"`
	Products []DetailedOrderProduct `json:"products"`
}

type DetailedOrderProduct struct {
	Product
	Quantity uint `json:"quantity"`
}

//* Service

type OrderService interface {
	Create(ctx context.Context, ord *Order) error
	GetAll(ctx context.Context) ([]Order, error)
	GetDetailedByID(ctx context.Context, ID, userID uuid.UUID) (*DetailedOrder, error)
	GetAllByUserID(ctx context.Context, ursID uuid.UUID) ([]Order, error)
	UpdateStatus(ctx context.Context, ID uuid.UUID, status string) error
	SetPaidStatus(ctx context.Context, ID uuid.UUID, paid bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

//* Repository

type OrderRepository interface {
	base.RepoCRUD[Order]
	FindWhere(ctx context.Context, field, cond string, val any) ([]Order, error)
	UpdateField(ctx context.Context, ID uuid.UUID, field string, val any) error
}

//* Status

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCancelled  = "cancelled"
	StatusShipped    = "shipped"
	StatusCompleted  = "completed"
)
