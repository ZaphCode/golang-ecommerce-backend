package core

import (
	"context"
	"fmt"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
)

type categoryService struct {
	catRepo  domain.CategoryRepository
	prodRepo domain.ProductRepository
}

func NewCategoryService(
	catRepo domain.CategoryRepository,
	prodRepo domain.ProductRepository,
) domain.CategoryService {
	return &categoryService{
		catRepo:  catRepo,
		prodRepo: prodRepo,
	}
}

func (s *categoryService) Create(ctx context.Context, c *domain.Category) error {
	cat, err := s.GetByName(ctx, c.Name)

	if err != nil {
		return err
	}

	if cat != nil {
		return fmt.Errorf("that category already exists")
	}

	ID, err := uuid.NewUUID()

	if err != nil {
		return fmt.Errorf("error generating uuid: %s", err)
	}

	c.ID = ID
	c.CreatedAt = time.Now().Unix()
	c.UpdatedAt = time.Now().Unix()

	return s.catRepo.Save(ctx, c)
}

func (s *categoryService) GetAll(ctx context.Context) ([]domain.Category, error) {
	return s.catRepo.Find(ctx)
}

func (s *categoryService) GetByID(ctx context.Context, ID uuid.UUID) (*domain.Category, error) {
	return s.catRepo.FindByID(ctx, ID)
}

func (s *categoryService) GetByName(ctx context.Context, n string) (*domain.Category, error) {
	cat, err := s.catRepo.FindByField(ctx, "Name", n)

	if err != nil {
		return nil, err
	}

	return cat, nil
}

func (s *categoryService) Delete(ctx context.Context, ID uuid.UUID) error {
	c, err := s.catRepo.FindByID(ctx, ID)

	if err != nil {
		return err
	}

	if c == nil {
		return fmt.Errorf("category not found")
	}

	ps, err := s.prodRepo.FindWhere(ctx, "Category", "==", c.Name)

	if err != nil {
		return err
	}

	if len(ps) > 0 {
		return fmt.Errorf("cannot remove %q category because it has products related", c.Name)
	}

	return s.catRepo.Remove(ctx, ID)
}
