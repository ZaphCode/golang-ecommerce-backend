package auth

import (
	"os"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/domain"
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/email"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/require"
)

// Auth handlers read secrets, header and cookie names from the config.
func TestMain(m *testing.M) {
	config.MustLoadConfig("../../../../config")
	os.Exit(m.Run())
}

// newTestHandler returns an AuthHandler backed by fresh in-memory repositories,
// so every test starts from the same data.
func newTestHandler() *AuthHandler {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)

	return NewAuthHandler(
		core.NewUserService(usrRepo),
		email.NewSmtpEmailService(),
		auth.NewJWTService(),
		validation.NewValidationService(),
	)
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
