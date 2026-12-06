package passreset

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryPasswordResetRepo_IncrementAttempts(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	repo := NewMemoryPasswordResetRepository(domain.PasswordReset{Model: base.Model{ID: id}})

	t.Run("concurrent calls get different values", func(t *testing.T) {
		const n = 50
		got := make([]int, n)
		var wg sync.WaitGroup

		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				v, err := repo.IncrementAttempts(ctx, id)
				assert.NoError(t, err)
				got[i] = v
			}(i)
		}
		wg.Wait()

		sort.Ints(got)
		for i, v := range got {
			require.Equal(t, i+1, v, "every call must get its own value")
		}

		reset, err := repo.FindByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, n, reset.Attempts)
	})

	t.Run("missing reset", func(t *testing.T) {
		_, err := repo.IncrementAttempts(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestMemoryPasswordResetRepo_RemoveExpired(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	expired := domain.PasswordReset{Model: base.Model{ID: uuid.New()}, ExpiresAt: now.Add(-time.Minute)}
	valid := domain.PasswordReset{Model: base.Model{ID: uuid.New()}, ExpiresAt: now.Add(time.Minute)}

	repo := NewMemoryPasswordResetRepository(expired, valid).(*memoryPasswordResetRepo)

	assert.Equal(t, 1, repo.removeExpired(now))

	_, err := repo.FindByID(ctx, expired.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound, "expired reset should be removed")

	_, err = repo.FindByID(ctx, valid.ID)
	assert.NoError(t, err, "valid reset should stay")
}

func TestNewMemoryPasswordResetRepositoryWithCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo := NewMemoryPasswordResetRepositoryWithCleanup(ctx, 10*time.Millisecond)

	expired := domain.PasswordReset{Model: base.Model{ID: uuid.New()}, ExpiresAt: time.Now().Add(-time.Minute)}
	require.NoError(t, repo.Save(ctx, &expired))

	assert.Eventually(t, func() bool {
		_, err := repo.FindByID(ctx, expired.ID)
		return err != nil
	}, time.Second, 10*time.Millisecond, "the cleanup should remove the expired reset")
}
