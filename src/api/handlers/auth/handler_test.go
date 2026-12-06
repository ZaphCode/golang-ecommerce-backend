package auth

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/repositories/passreset"
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/require"
)

// Auth handlers read secrets, header and cookie names from the config.
func TestMain(m *testing.M) {
	config.MustLoadConfig("../../../../config")
	os.Exit(m.Run())
}

// fakeEmailService records the codes instead of sending emails.
// It's safe for concurrent use: ForgotPassword sends from a goroutine.
type fakeEmailService struct {
	mu    sync.Mutex
	codes map[string][]string // email -> codes sent
}

func (f *fakeEmailService) SendChangePasswordEmail(email, _, code string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.codes[email] = append(f.codes[email], code)
	return nil
}

func (f *fakeEmailService) SendVerifyEmail(_, _, _ string) error { return nil }

func (f *fakeEmailService) sent(email string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.codes[email]...)
}

type testEnv struct {
	h         *AuthHandler
	mail      *fakeEmailService
	resetRepo domain.PasswordResetRepository
}

// newTestEnv returns an AuthHandler backed by fresh in-memory repositories,
// so every test starts from the same data, plus the fakes behind it.
func newTestEnv() testEnv {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)
	resetRepo := passreset.NewMemoryPasswordResetRepository()
	mail := &fakeEmailService{codes: map[string][]string{}}
	usrSvc := core.NewUserService(usrRepo)

	h := NewAuthHandler(
		usrSvc,
		core.NewPasswordResetService(usrSvc, resetRepo, mail, "test-secret"),
		mail,
		auth.NewJWTService(),
		validation.NewValidationService(),
	)

	return testEnv{h: h, mail: mail, resetRepo: resetRepo}
}

func newTestHandler() *AuthHandler {
	return newTestEnv().h
}

// authAs fakes the locals set by AuthMiddleware.AuthRequired for usr.
func authAs(usr domain.User) map[string]any {
	return map[string]any{
		utils.LocalUserData: &auth.Claims{ID: usr.ID, Role: usr.Role},
	}
}

// newToken creates a token for usr signed with secret. A negative exp creates
// an already expired token.
func newToken(t *testing.T, usr domain.User, exp time.Duration, secret string) string {
	t.Helper()

	token, err := auth.NewJWTService().CreateToken(auth.Claims{ID: usr.ID, Role: usr.Role}, exp, secret)
	require.NoError(t, err, "error creating testing token")

	return token
}
