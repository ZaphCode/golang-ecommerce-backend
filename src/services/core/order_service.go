package core

import (
	"context"
	"fmt"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
)

type orderService struct {
	ordRepo  domain.OrderRepository
	addrRepo domain.AddressRepository
	prodRepo domain.ProductRepository
}

func NewOrderService(
	ordRepo domain.OrderRepository,
	addrRepo domain.AddressRepository,
	prodRepo domain.ProductRepository,
) domain.OrderService {
	return &orderService{
		ordRepo:  ordRepo,
		addrRepo: addrRepo,
		prodRepo: prodRepo,
	}
}

func (s *orderService) Create(ctx context.Context, ord *domain.Order) error {
	ID, err := uuid.NewUUID()

	if err != nil {
		return fmt.Errorf("error generating uuid: %s", err)
	}

	if addr, err := s.addrRepo.FindByID(ctx, ord.AddressID); err != nil || addr == nil {
		return fmt.Errorf("invalid address id")
	}

	ord.ID = ID
	ord.Status = domain.StatusProcessing
	ord.CreatedAt = time.Now().Unix()
	ord.UpdatedAt = time.Now().Unix()

	if err := s.ordRepo.Save(ctx, ord); err != nil {
		return fmt.Errorf("error saving order: %w", err)
	}

	return nil
}

// GetDetailedByID returns the order with its address and products loaded.
// It returns (nil, nil) when the order doesn't exist or doesn't belong to userID,
// so callers can't tell other users' orders apart from missing ones.
func (s *orderService) GetDetailedByID(ctx context.Context, ID, userID uuid.UUID) (*domain.DetailedOrder, error) {
	ord, err := s.ordRepo.FindByID(ctx, ID)

	if err != nil {
		return nil, fmt.Errorf("error getting order: %w", err)
	}

	// Repositories return (nil, nil) when the resource doesn't exist.
	if ord == nil || ord.UserID != userID {
		return nil, nil
	}

	detailedOrder := domain.DetailedOrder{Order: *ord}

	addr, err := s.addrRepo.FindByID(ctx, ord.AddressID)

	if err != nil {
		return nil, fmt.Errorf("error getting address: %w", err)
	}

	// The address may have been deleted after the order was placed:
	// keep the order and leave the address empty.
	if addr != nil {
		detailedOrder.Address = *addr
	}

	for _, op := range ord.Products {
		prod, err := s.prodRepo.FindByID(ctx, op.ID)

		if err != nil {
			return nil, fmt.Errorf("error getting product: %w", err)
		}

		// Skip products that no longer exist instead of failing the whole order.
		if prod != nil {
			detailedOrder.Products = append(detailedOrder.Products, domain.DetailedOrderProduct{
				Product:  *prod,
				Quantity: op.Quantity,
			})
		}
	}

	return &detailedOrder, nil
}

func (s *orderService) GetAll(ctx context.Context) ([]domain.Order, error) {
	return s.ordRepo.Find(ctx)
}

func (s *orderService) UpdateStatus(ctx context.Context, ID uuid.UUID, status string) error {
	return s.ordRepo.UpdateField(ctx, ID, "Status", status)
}

func (s *orderService) SetPaidStatus(ctx context.Context, ID uuid.UUID, paid bool) error {
	return s.ordRepo.UpdateField(ctx, ID, "Paid", paid)
}

func (s *orderService) GetAllByUserID(ctx context.Context, ID uuid.UUID) ([]domain.Order, error) {
	return s.ordRepo.FindWhere(ctx, "UserID", "==", ID)
}

func (s *orderService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.ordRepo.Remove(ctx, ID)
}
