package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/ZaphCode/clean-arch/src/repositories/passreset"
	"github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeEmailService records the codes instead of sending emails.
type fakeEmailService struct {
	codes map[string][]string // email -> codes sent
	err   error
}

func (f *fakeEmailService) SendChangePasswordEmail(email, _, code string) error {
	if f.err != nil {
		return f.err
	}
	f.codes[email] = append(f.codes[email], code)
	return nil
}

func (f *fakeEmailService) SendVerifyEmail(_, _, _ string) error { return nil }

func (f *fakeEmailService) lastCode(email string) string {
	codes := f.codes[email]
	if len(codes) == 0 {
		return ""
	}
	return codes[len(codes)-1]
}

type passResetTestEnv struct {
	svc       domain.PasswordResetService
	usrSvc    domain.UserService
	resetRepo domain.PasswordResetRepository
	mail      *fakeEmailService
}

func newPassResetTestEnv() passResetTestEnv {
	usrSvc := NewUserService(user.NewMemoryUserRepository(utils.UserExp2))
	resetRepo := passreset.NewMemoryPasswordResetRepository()
	mail := &fakeEmailService{codes: map[string][]string{}}

	return passResetTestEnv{
		svc:       NewPasswordResetService(usrSvc, resetRepo, mail, "test-secret"),
		usrSvc:    usrSvc,
		resetRepo: resetRepo,
		mail:      mail,
	}
}

// expireCooldown moves the current reset back in time so a new one can be requested.
func (e passResetTestEnv) expireCooldown(t *testing.T) {
	t.Helper()
	old := time.Now().Add(-2 * domain.ResetCodeCooldown).Unix()
	require.NoError(t, e.resetRepo.Update(context.Background(), utils.UserExp2.ID, base.UpdateFields{"CreatedAt": old}))
}

func TestPasswordReset_RequestReset(t *testing.T) {
	ctx := context.Background()
	email := utils.UserExp2.Email

	t.Run("unknown email sends nothing", func(t *testing.T) {
		e := newPassResetTestEnv()

		require.NoError(t, e.svc.RequestReset(ctx, "nobody@nowhere.com"))
		assert.Empty(t, e.mail.codes)
	})

	t.Run("stores hashed code and sends it", func(t *testing.T) {
		e := newPassResetTestEnv()

		require.NoError(t, e.svc.RequestReset(ctx, email))

		code := e.mail.lastCode(email)
		assert.Len(t, code, domain.ResetCodeLength)

		reset, err := e.resetRepo.FindByID(ctx, utils.UserExp2.ID)
		require.NoError(t, err)
		require.NotNil(t, reset)
		assert.NotEqual(t, code, reset.CodeHash, "code must not be stored in plain text")
		assert.WithinDuration(t, time.Now().Add(domain.ResetCodeTTL), reset.ExpiresAt, 5*time.Second)
	})

	t.Run("cooldown avoids a second email", func(t *testing.T) {
		e := newPassResetTestEnv()

		require.NoError(t, e.svc.RequestReset(ctx, email))
		require.NoError(t, e.svc.RequestReset(ctx, email))
		assert.Len(t, e.mail.codes[email], 1)
	})

	t.Run("new request replaces the previous code", func(t *testing.T) {
		e := newPassResetTestEnv()

		require.NoError(t, e.svc.RequestReset(ctx, email))
		first := e.mail.lastCode(email)

		e.expireCooldown(t)
		require.NoError(t, e.svc.RequestReset(ctx, email))
		second := e.mail.lastCode(email)
		require.Len(t, e.mail.codes[email], 2)

		if first != second {
			assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, first, "newpass123"), domain.ErrInvalidCode)
		}
		assert.NoError(t, e.svc.ResetPassword(ctx, email, second, "newpass123"))
	})

	t.Run("email failure removes the reset", func(t *testing.T) {
		e := newPassResetTestEnv()
		e.mail.err = errors.New("smtp down")

		assert.Error(t, e.svc.RequestReset(ctx, email))

		_, err := e.resetRepo.FindByID(ctx, utils.UserExp2.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestPasswordReset_ResetPassword(t *testing.T) {
	ctx := context.Background()
	email := utils.UserExp2.Email

	t.Run("success changes the password and the code is single use", func(t *testing.T) {
		e := newPassResetTestEnv()
		require.NoError(t, e.svc.RequestReset(ctx, email))
		code := e.mail.lastCode(email)

		require.NoError(t, e.svc.ResetPassword(ctx, email, code, "newpass123"))

		_, err := e.usrSvc.GetByCredentials(ctx, email, "newpass123")
		assert.NoError(t, err)

		assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, code, "another123"), domain.ErrInvalidCode)
	})

	t.Run("no reset requested", func(t *testing.T) {
		e := newPassResetTestEnv()
		assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, "123456", "newpass123"), domain.ErrInvalidCode)
	})

	t.Run("unknown email", func(t *testing.T) {
		e := newPassResetTestEnv()
		assert.ErrorIs(t, e.svc.ResetPassword(ctx, "nobody@nowhere.com", "123456", "newpass123"), domain.ErrInvalidCode)
	})

	t.Run("expired code", func(t *testing.T) {
		e := newPassResetTestEnv()
		require.NoError(t, e.svc.RequestReset(ctx, email))
		code := e.mail.lastCode(email)

		require.NoError(t, e.resetRepo.Update(ctx, utils.UserExp2.ID, base.UpdateFields{"ExpiresAt": time.Now().Add(-time.Second)}))

		assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, code, "newpass123"), domain.ErrInvalidCode)

		_, err := e.resetRepo.FindByID(ctx, utils.UserExp2.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound, "expired reset should be removed")
	})

	t.Run("too many attempts invalidates the code", func(t *testing.T) {
		e := newPassResetTestEnv()
		require.NoError(t, e.svc.RequestReset(ctx, email))
		code := e.mail.lastCode(email)

		wrong := "000000"
		if code == wrong {
			wrong = "111111"
		}

		for i := 1; i <= domain.ResetCodeMaxAttempts; i++ {
			assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, wrong, "newpass123"), domain.ErrInvalidCode)
		}
		assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, code, "newpass123"), domain.ErrTooManyAttempts,
			"the attempt after the last one is rejected without checking the code")

		// Even the right code doesn't work anymore.
		assert.ErrorIs(t, e.svc.ResetPassword(ctx, email, code, "newpass123"), domain.ErrInvalidCode)
	})

	t.Run("parallel guesses can't exceed max attempts", func(t *testing.T) {
		e := newPassResetTestEnv()
		// Simulate the latency of a real database, so the parallel requests
		// overlap like they would against Firestore.
		svc := NewPasswordResetService(e.usrSvc, slowResetRepo{e.resetRepo}, e.mail, "test-secret")

		require.NoError(t, svc.RequestReset(ctx, email))
		code := e.mail.lastCode(email)

		// 100 different wrong codes sent at the same time.
		var wg sync.WaitGroup
		for i := 0; i < 100; i++ {
			guess := fmt.Sprintf("%06d", i)
			if guess == code {
				guess = "999999"
			}

			wg.Add(1)
			go func(guess string) {
				defer wg.Done()
				_ = svc.ResetPassword(ctx, email, guess, "newpass123")
			}(guess)
		}
		wg.Wait()

		// The burst used up every attempt, so the code is gone: even the right
		// one fails. Reading Attempts and saving Attempts+1 separately lets
		// parallel requests all see the same count and never burn the code.
		assert.ErrorIs(t, svc.ResetPassword(ctx, email, code, "newpass123"), domain.ErrInvalidCode)
	})
}

// slowResetRepo adds a small delay to FindByID, like a network round trip.
type slowResetRepo struct {
	domain.PasswordResetRepository
}

func (r slowResetRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.PasswordReset, error) {
	m, err := r.PasswordResetRepository.FindByID(ctx, id)
	time.Sleep(20 * time.Millisecond)
	return m, err
}

func TestGenerateCode(t *testing.T) {
	for i := 0; i < 100; i++ {
		code, err := generateCode(6)
		require.NoError(t, err)
		assert.Regexp(t, `^\d{6}$`, code)
	}
}
