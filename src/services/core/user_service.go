package core

import (
	"context"
	"errors"
	"fmt"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// TODO: Add addr repo to user service

type userService struct {
	usrRepo domain.UserRepository
}

func NewUserService(usrRepo domain.UserRepository) domain.UserService {
	return &userService{usrRepo: usrRepo}
}

func (s *userService) Create(ctx context.Context, user *domain.User) error {
	_, err := s.usrRepo.FindByField(ctx, "Email", user.Email)

	if err == nil {
		return fmt.Errorf("email %q taken: %w", user.Email, domain.ErrAlreadyExists)
	}

	if !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("error checking email: %w", err)
	}

	ID, err := uuid.NewUUID()

	if err != nil {
		return fmt.Errorf("uuid generation error: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		return fmt.Errorf("error hashing password: %w", err)
	}

	user.ID = ID
	user.Password = string(hash)
	user.CreatedAt = time.Now().Unix()
	user.UpdatedAt = time.Now().Unix()

	if user.Age == 0 {
		user.Age = 18
	}

	if user.Role == "" {
		user.Role = domain.UserRole
	}

	if user.ImageUrl == "" {
		user.ImageUrl = fmt.Sprintf("https://api.dicebear.com/5.x/bottts-neutral/svg?seed=%d", user.CreatedAt)
	}

	if err := s.usrRepo.Save(ctx, user); err != nil {
		return err
	}

	user.Password = ""

	return nil
}

func (s *userService) GetAll(ctx context.Context) ([]domain.User, error) {
	users, err := s.usrRepo.Find(ctx)

	if err != nil {
		return nil, err
	}

	for i := range users {
		hidePassword(&users[i])
	}

	return users, nil
}

func (s *userService) GetByID(ctx context.Context, ID uuid.UUID) (*domain.User, error) {
	user, err := s.usrRepo.FindByID(ctx, ID)

	if err != nil {
		return nil, err
	}

	hidePassword(user)

	return user, nil
}

func (s *userService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := s.usrRepo.FindByField(ctx, "Email", email)

	if err != nil {
		return nil, err
	}

	hidePassword(user)

	return user, nil
}

func (s *userService) VerifyEmail(ctx context.Context, ID uuid.UUID) error {
	return s.usrRepo.UpdateField(ctx, ID, "VerifiedEmail", true)
}

func (s *userService) GetByCredentials(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := s.usrRepo.FindByField(ctx, "Email", email)

	if err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}

	// Count the attempt before checking the password, atomically: otherwise
	// parallel requests could all pass before the first failure is saved.
	var retry time.Duration

	err = s.usrRepo.Modify(ctx, user.ID, func(u *domain.User) error {
		var ok bool
		retry, ok = registerLoginAttempt(u, time.Now())
		if !ok {
			return domain.ErrTooManyAttempts // blocked: nothing to save
		}
		return nil
	})

	if errors.Is(err, domain.ErrTooManyAttempts) {
		return nil, &domain.TooManyAttemptsError{RetryAfter: retry}
	}

	if err != nil {
		return nil, fmt.Errorf("error registering sign in attempt: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid password: %w", domain.ErrUnauthorized)
	}

	// Signed in: the failed attempts don't count anymore.
	if err := s.usrRepo.Update(ctx, user.ID, base.UpdateFields{
		"LoginAttempts":      0,
		"LoginAttemptsSince": time.Time{},
	}); err != nil {
		return nil, fmt.Errorf("error resetting sign in attempts: %w", err)
	}

	hidePassword(user)

	return user, nil
}

func (s *userService) UpdatePassword(ctx context.Context, ID uuid.UUID, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return fmt.Errorf("error hashing password: %w", err)
	}

	return s.usrRepo.UpdateField(ctx, ID, "Password", string(hash))
}

func (s *userService) Update(ctx context.Context, ID uuid.UUID, uf base.UpdateFields) error {
	delete(uf, "Email")
	delete(uf, "Model")
	return s.usrRepo.Update(ctx, ID, uf)
}

func (s *userService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.usrRepo.Remove(ctx, ID)
}

// Helper functions

// registerLoginAttempt records a sign in attempt of u at now. The window
// starts with the first attempt and lasts domain.LoginAttemptsWindow. Once it
// has domain.LoginMaxAttempts attempts, it records nothing and returns false
// and how long until the window ends.
func registerLoginAttempt(u *domain.User, now time.Time) (retryAfter time.Duration, ok bool) {
	windowEnd := u.LoginAttemptsSince.Add(domain.LoginAttemptsWindow)

	if !now.Before(windowEnd) {
		u.LoginAttempts = 0
		u.LoginAttemptsSince = now
		windowEnd = now.Add(domain.LoginAttemptsWindow)
	}

	if u.LoginAttempts >= domain.LoginMaxAttempts {
		return windowEnd.Sub(now), false
	}

	u.LoginAttempts++

	return 0, true
}

func hidePassword(user *domain.User) {
	if user != nil {
		user.Password = ""
	}
}
