package core

import (
	"context"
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
		return fmt.Errorf("error generating uuid: %s", err)
	}

	c, err := s.catRepo.FindByField(ctx, "Name", prod.Category)

	if err != nil {
		return err
	}

	if c == nil {
		return fmt.Errorf("category %q does not exist", prod.Category)
	}

	prod.ID = ID
	prod.CreatedAt = time.Now().Unix()
	prod.UpdatedAt = time.Now().Unix()

	s.prodRepo.Save(ctx, prod)

	return nil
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
	p, err := s.prodRepo.FindByID(ctx, ID)

	if err != nil || p == nil {
		return fmt.Errorf("error getting product")
	}

	if v, ok := uf["Category"]; ok {
		c, err := s.catRepo.FindByField(ctx, "Name", v)

		if err != nil {
			return err
		}

		if c == nil {
			return fmt.Errorf("invalid category field. that category does not exist")
		}
	}

	return s.prodRepo.Update(ctx, ID, uf)
}

func (s *prodService) SetAvailable(ctx context.Context, ID uuid.UUID, avl bool) error {
	p, err := s.prodRepo.FindByID(ctx, ID)

	if err != nil {
		return err
	}

	if p == nil {
		return fmt.Errorf("product not found")
	}

	return s.prodRepo.UpdateField(ctx, ID, "Available", avl)
}

func (s *prodService) Delete(ctx context.Context, ID uuid.UUID) error {
	p, err := s.prodRepo.FindByID(ctx, ID)

	if err != nil {
		return err
	}

	if p == nil {
		return fmt.Errorf("product not found")
	}

	return s.prodRepo.Remove(ctx, ID)
}

func (s *prodService) CalculateTotalPrice(ctx context.Context, ops []domain.OrderProduct) (int64, error) {
	if len(ops) == 0 || ops == nil {
		return 0, fmt.Errorf("missing products")
	}

	var total float32 = 0

	for _, op := range ops {
		p, err := s.prodRepo.FindByID(ctx, op.ID)

		if err != nil {
			return 0, err
		}

		if p == nil {
			return 0, fmt.Errorf("product %s not found", op.ID.String())
		}

		var price float32 = float32(p.Price) * ((float32(100) - float32(p.DiscountRate)) / 100) * float32(op.Quantity)

		total += price
	}

	return int64(total), nil
}
