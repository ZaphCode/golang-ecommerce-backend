package order

import (
	"context"
	"github.com/ZaphCode/clean-arch/src/utils"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
)

//* Implementation

type memoryOrderRepo struct {
	*utils.MemoryRepo[domain.Order]
}

//* Constructor

func NewMemoryOrderRepository(im ...domain.Order) domain.OrderRepository {
	repo := utils.NewMemoryRepo[domain.Order]()

	for _, m := range im {
		if err := repo.Save(context.Background(), &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryOrderRepo{repo}
}

// NewJSONOrderRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONOrderRepository(path string) domain.OrderRepository {
	repo := utils.NewMemoryRepo[domain.Order](path)

	return &memoryOrderRepo{repo}
}
