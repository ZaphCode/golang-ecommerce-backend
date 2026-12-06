package core

import (
	"context"
	"errors"
	"fmt"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
)

type prodService struct {
	prodRepo domain.ProductRepository
	catRepo  domain.CategoryRepository
}

func NewProductService(
	prodRepo domain.ProductRepository,
	catRepo domain.CategoryRepository,
) domain.ProductService {
	return &prodService{
		prodRepo: prodRepo,
		catRepo:  catRepo,
	}
}

func (s *prodService) Create(ctx context.Context, prod *domain.Product) error {
	ID, err := uuid.NewUUID()

	if err != nil {
		return fmt.Errorf("error generating uuid: %w", err)
	}

	if err := s.checkCategory(ctx, prod.Category); err != nil {
		return err
	}

	prod.ID = ID
	prod.CreatedAt = time.Now().Unix()
	prod.UpdatedAt = time.Now().Unix()

	return s.prodRepo.Save(ctx, prod)
}

func (s *prodService) GetAll(ctx context.Context) ([]domain.Product, error) {
	return s.prodRepo.Find(ctx)
}

func (s *prodService) GetByID(ctx context.Context, ID uuid.UUID) (*domain.Product, error) {
	return s.prodRepo.FindByID(ctx, ID)
}

func (s *prodService) GetLatestProds(ctx context.Context, lim ...int) ([]domain.Product, error) {
	prods, err := s.prodRepo.FindOrderBy(ctx, "CreatedAt", "DESC")
	if err != nil {
		return nil, err
	}

	if len(lim) <= 0 || lim[0] >= len(prods) {
		return prods, nil
	}
	return prods[:lim[0]], nil
}

func (s *prodService) GetByTags(ctx context.Context, tags ...string) ([]domain.Product, error) {
	return s.prodRepo.FindWhere(ctx, "Tags", "array-contains-any", tags)
}

func (s *prodService) GetByCategory(ctx context.Context, c string) ([]domain.Product, error) {
	return s.prodRepo.FindWhere(ctx, "Category", "==", c)
}

func (s *prodService) Update(ctx context.Context, ID uuid.UUID, uf base.UpdateFields) error {
	if _, err := s.prodRepo.FindByID(ctx, ID); err != nil {
		return err
	}

	if v, ok := uf["Category"]; ok {
		name, ok := v.(string)

		if !ok {
			return fmt.Errorf("category must be a string: %w", domain.ErrInvalidInput)
		}

		if err := s.checkCategory(ctx, name); err != nil {
			return err
		}
	}

	return s.prodRepo.Update(ctx, ID, uf)
}

func (s *prodService) SetAvailable(ctx context.Context, ID uuid.UUID, avl bool) error {
	return s.prodRepo.UpdateField(ctx, ID, "Available", avl)
}

func (s *prodService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.prodRepo.Remove(ctx, ID)
}

func (s *prodService) CalculateTotalPrice(ctx context.Context, ops []domain.OrderProduct) (int64, error) {
	if len(ops) == 0 || ops == nil {
		return 0, fmt.Errorf("missing products: %w", domain.ErrInvalidInput)
	}

	var total float32 = 0

	for _, op := range ops {
		p, err := s.prodRepo.FindByID(ctx, op.ID)

		// A missing product is a bad request body, not a missing resource.
		if errors.Is(err, domain.ErrNotFound) {
			return 0, fmt.Errorf("product %s not found: %w", op.ID, domain.ErrInvalidInput)
		}

		if err != nil {
			return 0, err
		}

		var price float32 = float32(p.Price) * ((float32(100) - float32(p.DiscountRate)) / 100) * float32(op.Quantity)

		total += price
	}

	return int64(total), nil
}

// checkCategory returns domain.ErrInvalidInput when the category doesn't exist.
func (s *prodService) checkCategory(ctx context.Context, name string) error {
	_, err := s.catRepo.FindByField(ctx, "Name", name)

	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("category %q does not exist: %w", name, domain.ErrInvalidInput)
	}

	return err
}
