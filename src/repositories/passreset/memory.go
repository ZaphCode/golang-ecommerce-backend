package passreset

import (
	"context"
	"log"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
)

//* Implementation

type memoryPasswordResetRepo struct {
	*utils.MemoryRepo[domain.PasswordReset]
}

//* Constructor

func NewMemoryPasswordResetRepository(im ...domain.PasswordReset) domain.PasswordResetRepository {
	repo := utils.NewMemoryRepo[domain.PasswordReset]()
	ctx := context.Background()

	for _, m := range im {
		if err := repo.Save(ctx, &m); err != nil {
			log.Fatal(err)
		}
	}

	return &memoryPasswordResetRepo{repo}
}

// NewJSONPasswordResetRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONPasswordResetRepository(path string) domain.PasswordResetRepository {
	repo := utils.NewMemoryRepo[domain.PasswordReset](path)

	return &memoryPasswordResetRepo{repo}
}
