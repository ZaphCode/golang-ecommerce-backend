package payment

import (
	"context"
	"fmt"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/customer"
	"github.com/stripe/stripe-go/v74/paymentintent"
	"github.com/stripe/stripe-go/v74/paymentmethod"
)

//! THIS TESTS DON'T WORK TOGETHER BECAUSE THE PM IS USED TWICE

//* Implementation

type stripeServiceImpl struct {
	usrRepo domain.UserRepository
}

//* Constructor

func NewStripePaymentService(sk string, usrRepo domain.UserRepository) PaymentService {
	stripe.Key = sk
	return &stripeServiceImpl{usrRepo: usrRepo}
}

func (s *stripeServiceImpl) MakePayment(ctx context.Context, cusID, pmID string, amount int64) error {
	pm, err := paymentmethod.Get(pmID, &stripe.PaymentMethodParams{
		Params: stripe.Params{Context: ctx},
	})

	if err != nil {
		return err
	}

	if pm.Customer != nil {
		if pm.Customer.ID != cusID {
			return fmt.Errorf("this payment method is associated to another customer: %w", domain.ErrForbidden)
		}
	}

	piID, err := s.createPaymentIntent(ctx, cusID, amount)

	if err != nil {
		return err
	}

	_, err = paymentintent.Confirm(piID, &stripe.PaymentIntentConfirmParams{
		Params:        stripe.Params{Context: ctx},
		PaymentMethod: stripe.String(pm.ID),
	})

	if err != nil {
		return fmt.Errorf("error confirming the payment intent: %w", err)
	}

	return nil
}

func (s *stripeServiceImpl) GetOrCreateCustomerID(ctx context.Context, uid uuid.UUID) (string, error) {
	usr, err := s.usrRepo.FindByID(ctx, uid)

	if err != nil {
		return "", fmt.Errorf("error getting user: %w", err)
	}

	if usr.CustomerID != "" {
		return usr.CustomerID, nil
	}

	params := &stripe.CustomerParams{
		Params:      stripe.Params{Context: ctx},
		Email:       stripe.String(usr.Email),
		Name:        stripe.String(usr.Username),
		Description: stripe.String("From user: " + uid.String()),
	}

	cus, err := customer.New(params)

	if err != nil {
		return "", fmt.Errorf("error creating customer: %w", err)
	}

	if err := s.usrRepo.UpdateField(ctx, uid, "CustomerID", cus.ID); err != nil {
		return "", fmt.Errorf("error updating customer id: %w", err)
	}

	return cus.ID, nil
}

func (*stripeServiceImpl) DeleteCustomer(ctx context.Context, cusID string) error {
	_, err := customer.Del(cusID, &stripe.CustomerParams{
		Params: stripe.Params{Context: ctx},
	})

	if err != nil {
		return fmt.Errorf("error deleting customer from stripe api. %w", err)
	}

	return nil
}

func (*stripeServiceImpl) AttachCardToCustomer(ctx context.Context, cardID, cusID string) error {
	params := &stripe.PaymentMethodAttachParams{
		Params:   stripe.Params{Context: ctx},
		Customer: stripe.String(cusID),
	}

	_, err := paymentmethod.Attach(
		cardID,
		params,
	)

	if err != nil {
		return err
	}

	return nil
}

func (*stripeServiceImpl) GetCustomerCards(ctx context.Context, custID string) ([]Card, error) {
	params := &stripe.PaymentMethodListParams{
		ListParams: stripe.ListParams{Context: ctx},
		Customer:   stripe.String(custID),
		Type:       stripe.String("card"),
	}

	var cards []Card

	i := paymentmethod.List(params)

	for i.Next() {
		pm := i.PaymentMethod()

		log.Println(pm.Metadata)

		card := Card{
			CustomerID: pm.Customer.ID,
			Country:    pm.Card.Country,
			ExpMonth:   uint16(pm.Card.ExpMonth),
			ExpYear:    uint16(pm.Card.ExpYear),
			Brand:      string(pm.Card.Brand),
			PaymentID:  pm.ID,
			Name:       pm.BillingDetails.Name,
			Last4:      pm.Card.Last4,
		}

		cards = append(cards, card)
	}

	if err := i.Err(); err != nil {
		return nil, fmt.Errorf("error listing customer cards: %w", err)
	}

	return cards, nil
}

func (*stripeServiceImpl) DetachCardFromCustomer(ctx context.Context, cardID, cusID string) error {
	_, err := paymentmethod.Detach(cardID, &stripe.PaymentMethodDetachParams{
		Params: stripe.Params{Context: ctx},
	})

	return err
}

func (s *stripeServiceImpl) createPaymentIntent(ctx context.Context, cusID string, amount int64) (string, error) {
	params := &stripe.PaymentIntentParams{
		Params:   stripe.Params{Context: ctx},
		Amount:   stripe.Int64(amount),
		Currency: stripe.String(string(stripe.CurrencyUSD)),
		PaymentMethodTypes: []*string{
			stripe.String("card"),
		},
		Customer: stripe.String(cusID),
	}

	pi, err := paymentintent.New(params)

	if err != nil {
		return "", fmt.Errorf("error creating payment intent: %w", err)
	}

	return pi.ID, nil
}
