package core

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/ZaphCode/clean-arch/src/services/email"
)

type passwordResetService struct {
	usrSvc    domain.UserService
	resetRepo domain.PasswordResetRepository
	emailSvc  email.EmailService
	secret    []byte
}

// NewPasswordResetService creates the forgot-password service.
// secret is the key used to HMAC the codes before storing them.
func NewPasswordResetService(
	usrSvc domain.UserService,
	resetRepo domain.PasswordResetRepository,
	emailSvc email.EmailService,
	secret string,
) domain.PasswordResetService {
	return &passwordResetService{
		usrSvc:    usrSvc,
		resetRepo: resetRepo,
		emailSvc:  emailSvc,
		secret:    []byte(secret),
	}
}

func (s *passwordResetService) RequestReset(ctx context.Context, email string) error {
	usr, err := s.usrSvc.GetByEmail(ctx, email)

	if errors.Is(err, domain.ErrNotFound) {
		return nil // don't reveal that the email isn't registered
	}

	if err != nil {
		return fmt.Errorf("error getting user: %w", err)
	}

	prev, err := s.resetRepo.FindByID(ctx, usr.ID)

	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("error getting password reset: %w", err)
	}

	if prev != nil {
		if time.Since(time.Unix(prev.CreatedAt, 0)) < domain.ResetCodeCooldown {
			return nil
		}

		if err := s.resetRepo.Remove(ctx, usr.ID); err != nil {
			return fmt.Errorf("error removing previous password reset: %w", err)
		}
	}

	code, err := generateCode(domain.ResetCodeLength)

	if err != nil {
		return fmt.Errorf("error generating code: %w", err)
	}

	now := time.Now()

	reset := domain.PasswordReset{
		Model: base.Model{
			ID:        usr.ID,
			CreatedAt: now.Unix(),
			UpdatedAt: now.Unix(),
		},
		CodeHash:  s.hashCode(code),
		ExpiresAt: now.Add(domain.ResetCodeTTL),
	}

	if err := s.resetRepo.Save(ctx, &reset); err != nil {
		return fmt.Errorf("error saving password reset: %w", err)
	}

	if err := s.emailSvc.SendChangePasswordEmail(usr.Email, usr.Username, code); err != nil {
		// Remove it so the user can ask again right away instead of waiting the cooldown.
		_ = s.resetRepo.Remove(ctx, usr.ID)
		return fmt.Errorf("error sending email: %w", err)
	}

	return nil
}

func (s *passwordResetService) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	usr, err := s.usrSvc.GetByEmail(ctx, email)

	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode
	}

	if err != nil {
		return fmt.Errorf("error getting user: %w", err)
	}

	reset, err := s.resetRepo.FindByID(ctx, usr.ID)

	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode
	}

	if err != nil {
		return fmt.Errorf("error getting password reset: %w", err)
	}

	if reset.IsExpired() {
		_ = s.resetRepo.Remove(ctx, usr.ID)
		return domain.ErrInvalidCode
	}

	// Count the attempt before checking the code, atomically: if we read
	// Attempts, compared and then saved Attempts+1, parallel requests would all
	// read the same value and get unlimited guesses.
	attempts, err := s.resetRepo.IncrementAttempts(ctx, usr.ID)

	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrInvalidCode // removed by a concurrent request
	}

	if err != nil {
		return fmt.Errorf("error counting attempt: %w", err)
	}

	if attempts > domain.ResetCodeMaxAttempts {
		_ = s.resetRepo.Remove(ctx, usr.ID)
		return domain.ErrTooManyAttempts
	}

	if !hmac.Equal([]byte(s.hashCode(code)), []byte(reset.CodeHash)) {
		return domain.ErrInvalidCode
	}

	if err := s.usrSvc.UpdatePassword(ctx, usr.ID, newPassword); err != nil {
		return fmt.Errorf("error updating password: %w", err)
	}

	// The code is single use.
	if err := s.resetRepo.Remove(ctx, usr.ID); err != nil {
		return fmt.Errorf("error removing password reset: %w", err)
	}

	return nil
}

// Helpers

func (s *passwordResetService) hashCode(code string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))
}

// generateCode returns a random numeric code of n digits, using crypto/rand.
func generateCode(n int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)

	v, err := rand.Int(rand.Reader, max)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%0*d", n, v), nil
}
