package product

import (
	"context"
	"github.com/ZaphCode/clean-arch/src/utils"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
)

//* Implementation

type memoryProductRepo struct {
	*utils.MemoryRepo[domain.Product]
}

//* Constructor

func NewMemoryProductRepository(im ...domain.Product) domain.ProductRepository {
	repo := utils.NewMemoryRepo[domain.Product]()

	for _, m := range im {
		if err := repo.Save(context.Background(), &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryProductRepo{repo}
}

// NewJSONProductRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONProductRepository(path string) domain.ProductRepository {
	repo := utils.NewMemoryRepo[domain.Product](path)

	return &memoryProductRepo{repo}
}
