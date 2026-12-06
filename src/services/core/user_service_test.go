package core

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type UserServiceSuite struct {
	suite.Suite
	service *userService
}

func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(UserServiceSuite))
}

func (s *UserServiceSuite) SetupSuite() {
	s.T().Logf("\n-------------- init ---------------")

	usrRepo := user.NewMemoryUserRepository(utils.UserExp2)

	s.service = &userService{
		usrRepo: usrRepo,
	}
}

func (s *UserServiceSuite) TestUserService_GetAll() {
	users, err := s.service.GetAll(context.Background())

	s.NoError(err)

	s.T().Logf("%+v", users)
}

func TestRegisterLoginAttempt(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("blocks until the window ends", func(t *testing.T) {
		u := domain.User{}

		for i := 1; i <= domain.LoginMaxAttempts; i++ {
			_, ok := registerLoginAttempt(&u, start.Add(time.Duration(i)*time.Minute/2))
			require.True(t, ok, "attempt %d should pass", i)
		}

		retry, ok := registerLoginAttempt(&u, start.Add(3*time.Minute))
		assert.False(t, ok)
		assert.Equal(t, 2*time.Minute+30*time.Second, retry, "the window started with the first attempt (12:00:30) and ends at 12:05:30")
		assert.Equal(t, domain.LoginMaxAttempts, u.LoginAttempts, "blocked attempts aren't recorded")
	})

	t.Run("a new window starts when the previous one ends", func(t *testing.T) {
		u := domain.User{}

		for i := 0; i < domain.LoginMaxAttempts; i++ {
			registerLoginAttempt(&u, start)
		}

		_, ok := registerLoginAttempt(&u, start.Add(domain.LoginAttemptsWindow))
		assert.True(t, ok)
		assert.Equal(t, 1, u.LoginAttempts)
		assert.Equal(t, start.Add(domain.LoginAttemptsWindow), u.LoginAttemptsSince)
	})
}

func TestUserService_GetByCredentials(t *testing.T) {
	ctx := context.Background()
	email, password := utils.UserAdmin.Email, "menosfapi33"

	newService := func() domain.UserService {
		return NewUserService(user.NewMemoryUserRepository(utils.UserAdmin))
	}

	t.Run("blocks the account after max attempts", func(t *testing.T) {
		svc := newService()

		for i := 0; i < domain.LoginMaxAttempts; i++ {
			_, err := svc.GetByCredentials(ctx, email, "wrong-password")
			require.ErrorIs(t, err, domain.ErrUnauthorized)
		}

		_, err := svc.GetByCredentials(ctx, email, password)
		require.ErrorIs(t, err, domain.ErrTooManyAttempts, "blocked even with the right password")

		var tooMany *domain.TooManyAttemptsError
		require.True(t, errors.As(err, &tooMany))
		assert.InDelta(t, domain.LoginAttemptsWindow, tooMany.RetryAfter, float64(10*time.Second))
	})

	t.Run("signing in resets the attempts", func(t *testing.T) {
		svc := newService()

		for i := 0; i < domain.LoginMaxAttempts-1; i++ {
			_, _ = svc.GetByCredentials(ctx, email, "wrong-password")
		}

		usr, err := svc.GetByCredentials(ctx, email, password)
		require.NoError(t, err)
		assert.Empty(t, usr.Password, "the password hash is never returned")

		for i := 0; i < domain.LoginMaxAttempts; i++ {
			_, err := svc.GetByCredentials(ctx, email, "wrong-password")
			require.ErrorIs(t, err, domain.ErrUnauthorized, "attempt %d after signing in", i+1)
		}
	})

	t.Run("parallel attempts never exceed max", func(t *testing.T) {
		svc := newService()

		var checked int32 // attempts that got to compare the password
		var wg sync.WaitGroup

		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := svc.GetByCredentials(ctx, email, "wrong-password"); errors.Is(err, domain.ErrUnauthorized) {
					atomic.AddInt32(&checked, 1)
				}
			}()
		}
		wg.Wait()

		assert.Equal(t, int32(domain.LoginMaxAttempts), checked)
	})

	t.Run("unknown email", func(t *testing.T) {
		_, err := newService().GetByCredentials(ctx, "nobody@nowhere.com", password)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}
