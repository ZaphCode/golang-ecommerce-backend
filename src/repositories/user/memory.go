package user

import (
	"context"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
)

//* Implementation

type memoryUserRepo struct {
	*utils.MemoryRepo[domain.User]
}

//* Constructor

func NewMemoryUserRepository(im ...domain.User) domain.UserRepository {
	repo := utils.NewMemoryRepo[domain.User]()

	for _, m := range im {
		if err := repo.Save(context.Background(), &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryUserRepo{repo}
}

// NewJSONUserRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONUserRepository(path string) domain.UserRepository {
	repo := utils.NewMemoryRepo[domain.User](path)

	return &memoryUserRepo{repo}
}
