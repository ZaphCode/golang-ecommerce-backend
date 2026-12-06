package passreset

import (
	"context"
	"log"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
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

// NewMemoryPasswordResetRepositoryWithCleanup returns an in-memory repository
// that removes the expired resets every interval until ctx is cancelled.
// Without it, codes that are requested but never used stay in memory until
// the server restarts.
func NewMemoryPasswordResetRepositoryWithCleanup(ctx context.Context, interval time.Duration) domain.PasswordResetRepository {
	repo := &memoryPasswordResetRepo{utils.NewMemoryRepo[domain.PasswordReset]()}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				repo.removeExpired(now)
			}
		}
	}()

	return repo
}

// NewJSONPasswordResetRepository returns an in-memory repository backed by a JSON file:
// data is loaded from path on startup and written back on every change.
func NewJSONPasswordResetRepository(path string) domain.PasswordResetRepository {
	repo := utils.NewMemoryRepo[domain.PasswordReset](path)

	return &memoryPasswordResetRepo{repo}
}

//* Methods

func (r *memoryPasswordResetRepo) IncrementAttempts(ctx context.Context, ID uuid.UUID) (int, error) {
	var attempts int

	err := r.Modify(ctx, ID, func(m *domain.PasswordReset) error {
		m.Attempts++
		attempts = m.Attempts
		return nil
	})

	return attempts, err
}

// removeExpired deletes the resets that expired before now.
func (r *memoryPasswordResetRepo) removeExpired(now time.Time) int {
	return r.RemoveWhere(func(m domain.PasswordReset) bool {
		return now.After(m.ExpiresAt)
	})
}
