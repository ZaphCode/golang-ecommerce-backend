package middlewares

import (
	"net/http"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestAuthRequired(t *testing.T) {
	m := NewAuthMiddleware(auth.NewJWTService())
	cfg := config.Get().Api

	accessToken := newToken(t, utils.UserExp1, time.Minute, cfg.AccessTokenSecret)
	expiredToken := newToken(t, utils.UserExp1, -time.Minute, cfg.AccessTokenSecret)
	refreshToken := newToken(t, utils.UserExp1, time.Minute, cfg.RefreshTokenSecret)

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing access token",
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "invalid access token",
			Headers:    map[string]string{cfg.AccessTokenHeader: "dsfal;l;fkda;lfka;lf33v/fadsfa"},
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "expired access token",
			Headers:    map[string]string{cfg.AccessTokenHeader: expiredToken},
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "token signed with another secret",
			Headers:    map[string]string{cfg.AccessTokenHeader: refreshToken},
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "valid access token",
			Headers:    map[string]string{cfg.AccessTokenHeader: accessToken},
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				ud, ok := utils.RespData(t, body)["user_data"].(map[string]any)
				assert.True(t, ok, "user data should be set in locals")
				assert.Equal(t, utils.UserExp1.ID.String(), ud["id"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", okHandler, testCases, m.AuthRequired)
}

func TestRoleRequired(t *testing.T) {
	m := NewAuthMiddleware(auth.NewJWTService())

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing auth user data",
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user without the role",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusForbidden,
		},
		{
			Desc:       "user with the role",
			Locals:     authAs(utils.UserExp2),
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "admin can access any role",
			Locals:     authAs(utils.UserAdmin),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", okHandler, testCases, m.RoleRequired(domain.ModeratorRole))
}
