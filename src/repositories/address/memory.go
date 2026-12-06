package address

import (
	"context"
	"github.com/ZaphCode/clean-arch/src/utils"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
)

//* Implementation

type memoryAddressRepo struct {
	*utils.MemoryRepo[domain.Address]
}

//* Constructor

func NewMemoryAddressRepository(im ...domain.Address) domain.AddressRepository {
	repo := utils.NewMemoryRepo[domain.Address]()

	for _, m := range im {
		if err := repo.Save(context.Background(), &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryAddressRepo{repo}
}

// NewJSONAddressRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONAddressRepository(path string) domain.AddressRepository {
	repo := utils.NewMemoryRepo[domain.Address](path)

	return &memoryAddressRepo{repo}
}
