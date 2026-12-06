package middlewares

import (
	"os"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

// Middlewares read secrets and header names from the config.
func TestMain(m *testing.M) {
	config.MustLoadConfig("../../../config")
	os.Exit(m.Run())
}

// okHandler is the handler behind the middleware under test: it responds 200
// with the locals the middlewares set.
func okHandler(c *fiber.Ctx) error {
	return utils.Handler{}.RespOK(c, fiber.StatusOK, "ok", fiber.Map{
		"user_data":   c.Locals(utils.LocalUserData),
		"customer_id": c.Locals(utils.LocalCustomerID),
	})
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
