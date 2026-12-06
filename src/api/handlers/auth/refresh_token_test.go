package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/utils"
)

func TestRefreshToken(t *testing.T) {
	h := newTestHandler()
	cfg := config.Get().Api

	refreshToken := newToken(t, utils.UserAdmin, time.Minute, cfg.RefreshTokenSecret)
	expiredToken := newToken(t, utils.UserAdmin, -time.Minute, cfg.RefreshTokenSecret)
	accessToken := newToken(t, utils.UserAdmin, time.Minute, cfg.AccessTokenSecret)

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing refresh token",
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "invalid refresh token",
			Path:       "/?method=header",
			Headers:    map[string]string{cfg.RefreshTokenHeader: "dsfal;l;fkda;lfka;lf33v/fadsfa"},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "expired refresh token",
			Path:       "/?method=header",
			Headers:    map[string]string{cfg.RefreshTokenHeader: expiredToken},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "token signed with another secret",
			Path:       "/?method=header",
			Headers:    map[string]string{cfg.RefreshTokenHeader: accessToken},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "refresh success by header",
			Path:       "/?method=header",
			Headers:    map[string]string{cfg.RefreshTokenHeader: refreshToken},
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "refresh success by cookie",
			Headers:    map[string]string{"Cookie": cfg.RefreshTokenCookie + "=" + refreshToken},
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.RefreshToken, testCases)
}
