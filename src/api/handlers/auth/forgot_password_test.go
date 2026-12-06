package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestForgotPassword(t *testing.T) {
	e := newTestEnv()
	unknown := "nobody@nowhere.com"

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc:       "invalid email",
			Body:       dtos.ForgotPasswordDTO{Email: "foo@testingcom"},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "unknown email answers the same",
			Body:       dtos.ForgotPasswordDTO{Email: unknown},
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "registered email gets a code",
			Body:       dtos.ForgotPasswordDTO{Email: utils.UserExp2.Email},
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, _ map[string]any) {
				// The email is sent in the background.
				assert.Eventually(t, func() bool {
					return len(e.mail.sent(utils.UserExp2.Email)) == 1
				}, 2*time.Second, 10*time.Millisecond)
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", e.h.ForgotPassword, testCases)

	assert.Empty(t, e.mail.sent(unknown))
}
