package auth

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/domain/base"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResetPassword(t *testing.T) {
	ctx := context.Background()
	usr := utils.UserExp2
	newPass := "brandnewpass"

	// requestCode asks for a code through the service and returns it.
	requestCode := func(t *testing.T, e testEnv) string {
		t.Helper()
		require.NoError(t, e.h.resetSvc.RequestReset(ctx, usr.Email))
		codes := e.mail.sent(usr.Email)
		require.NotEmpty(t, codes)
		return codes[len(codes)-1]
	}

	// wrongCode returns a valid-looking code that isn't code.
	wrongCode := func(code string) string {
		if code == "000000" {
			return "111111"
		}
		return "000000"
	}

	t.Run("flow", func(t *testing.T) {
		e := newTestEnv()
		code := requestCode(t, e)

		testCases := []utils.HandlerTestCase{
			{
				Desc:       "unprocessable body",
				WantStatus: http.StatusUnprocessableEntity,
			},
			{
				Desc:       "invalid body",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: "12a45", Password: "short"},
				WantStatus: http.StatusBadRequest,
			},
			{
				Desc:       "unknown email",
				Body:       dtos.ResetPasswordDTO{Email: "nobody@nowhere.com", Code: code, Password: newPass},
				WantStatus: http.StatusBadRequest,
			},
			{
				Desc:       "wrong code",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: wrongCode(code), Password: newPass},
				WantStatus: http.StatusBadRequest,
			},
			{
				Desc:       "reset success",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: code, Password: newPass},
				WantStatus: http.StatusOK,
				Check: func(t *testing.T, _ map[string]any) {
					_, err := e.h.usrSvc.GetByCredentials(ctx, usr.Email, newPass)
					assert.NoError(t, err, "should sign in with the new password")
				},
			},
			{
				Desc:       "code can't be reused",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: code, Password: "anotherpass"},
				WantStatus: http.StatusBadRequest,
			},
		}

		utils.RunHandlerTests(t, http.MethodPost, "/", e.h.ResetPassword, testCases)
	})

	t.Run("too many attempts", func(t *testing.T) {
		e := newTestEnv()
		code := requestCode(t, e)

		attempts := domain.ResetCodeMaxAttempts - 1
		require.NoError(t, e.resetRepo.Update(ctx, usr.ID, base.UpdateFields{"Attempts": attempts}))

		testCases := []utils.HandlerTestCase{
			{
				Desc:       "last wrong attempt",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: wrongCode(code), Password: newPass},
				WantStatus: http.StatusBadRequest,
			},
			{
				Desc:       "next attempt is rejected, even with the right code",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: code, Password: newPass},
				WantStatus: http.StatusTooManyRequests,
			},
			{
				Desc:       "the code was removed",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: code, Password: newPass},
				WantStatus: http.StatusBadRequest,
			},
		}

		utils.RunHandlerTests(t, http.MethodPost, "/", e.h.ResetPassword, testCases)
	})

	t.Run("expired code", func(t *testing.T) {
		e := newTestEnv()
		code := requestCode(t, e)

		require.NoError(t, e.resetRepo.Update(ctx, usr.ID, base.UpdateFields{"ExpiresAt": time.Now().Add(-time.Second)}))

		testCases := []utils.HandlerTestCase{
			{
				Desc:       "expired",
				Body:       dtos.ResetPasswordDTO{Email: usr.Email, Code: code, Password: newPass},
				WantStatus: http.StatusBadRequest,
			},
		}

		utils.RunHandlerTests(t, http.MethodPost, "/", e.h.ResetPassword, testCases)
	})
}
