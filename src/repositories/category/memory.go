package category

import (
	"context"
	"github.com/ZaphCode/clean-arch/src/utils"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
)

//* Implementation

type memoryCategoryRepo struct {
	*utils.MemoryRepo[domain.Category]
}

//* Constructor

func NewMemoryCategoryRepository(im ...domain.Category) domain.CategoryRepository {
	repo := utils.NewMemoryRepo[domain.Category]()

	for _, m := range im {
		if err := repo.Save(context.Background(), &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryCategoryRepo{repo}
}

// NewJSONCategoryRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONCategoryRepository(path string) domain.CategoryRepository {
	repo := utils.NewMemoryRepo[domain.Category](path)

	return &memoryCategoryRepo{repo}
}
