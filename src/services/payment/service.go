package payment

import (
	"context"

	"github.com/google/uuid"
)

//* Service

type PaymentService interface {
	//CreatePaymentIntent(cusID string, amount int64) (string, error)
	GetOrCreateCustomerID(ctx context.Context, uid uuid.UUID) (string, error)
	DeleteCustomer(ctx context.Context, cusID string) error
	MakePayment(ctx context.Context, cusID, pmID string, amount int64) error
	GetCustomerCards(ctx context.Context, custID string) ([]Card, error)
	AttachCardToCustomer(ctx context.Context, cardID, cusID string) error
	DetachCardFromCustomer(ctx context.Context, cardID, cusID string) error
}

//* Models

type Card struct {
	CustomerID string `json:"customer_id"`
	Country    string `json:"country"`
	Name       string `json:"name"`
	ExpMonth   uint16 `json:"exp_month"`
	ExpYear    uint16 `json:"exp_year"`
	Brand      string `json:"brand"`
	Last4      string `json:"last4"`
	PaymentID  string `json:"payment_id"` // todo: change for "-"
}
