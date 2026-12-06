package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestSignIn(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc:       "invalid request body",
			Body:       dtos.SigninDTO{Email: "test@gmailcom"},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "user not found answers like a wrong password",
			Body:       dtos.SigninDTO{Email: "test@gmail.com", Password: "password"},
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "wrong password",
			Body:       dtos.SigninDTO{Email: utils.UserAdmin.Email, Password: "menosfapi3"},
			WantStatus: http.StatusUnauthorized,
		},
		{
			Desc:       "sign in success",
			Body:       dtos.SigninDTO{Email: utils.UserAdmin.Email, Password: "menosfapi33"},
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.NotEmpty(t, data["access_token"])
				assert.NotEmpty(t, data["refresh_token"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.SignIn, testCases)
}

func TestSignIn_AttemptsLimit(t *testing.T) {
	wrong := dtos.SigninDTO{Email: utils.UserAdmin.Email, Password: "wrong-password"}
	right := dtos.SigninDTO{Email: utils.UserAdmin.Email, Password: "menosfapi33"}

	wrongCases := func(n int) []utils.HandlerTestCase {
		tcs := make([]utils.HandlerTestCase, n)
		for i := range tcs {
			tcs[i] = utils.HandlerTestCase{Desc: "wrong password", Body: wrong, WantStatus: http.StatusUnauthorized}
		}
		return tcs
	}

	t.Run("blocks the account after max failed attempts", func(t *testing.T) {
		h := newTestHandler()

		testCases := append(wrongCases(domain.LoginMaxAttempts),
			utils.HandlerTestCase{
				Desc:       "one more attempt is blocked",
				Body:       wrong,
				WantStatus: http.StatusTooManyRequests,
			},
			utils.HandlerTestCase{
				Desc:       "even with the right password",
				Body:       right,
				WantStatus: http.StatusTooManyRequests,
			},
			utils.HandlerTestCase{
				Desc:       "other accounts are not affected",
				Body:       dtos.SigninDTO{Email: utils.UserExp1.Email, Password: "wrong-password"},
				WantStatus: http.StatusUnauthorized,
			},
		)

		utils.RunHandlerTests(t, http.MethodPost, "/", h.SignIn, testCases)
	})

	t.Run("a successful sign in resets the attempts", func(t *testing.T) {
		h := newTestHandler()

		testCases := wrongCases(domain.LoginMaxAttempts - 1)
		testCases = append(testCases, utils.HandlerTestCase{Desc: "sign in", Body: right, WantStatus: http.StatusOK})
		testCases = append(testCases, wrongCases(domain.LoginMaxAttempts)...)

		utils.RunHandlerTests(t, http.MethodPost, "/", h.SignIn, testCases)
	})

	t.Run("the 429 says when to retry", func(t *testing.T) {
		h := newTestHandler()

		testCases := append(wrongCases(domain.LoginMaxAttempts), utils.HandlerTestCase{
			Desc:       "blocked",
			Body:       wrong,
			WantStatus: http.StatusTooManyRequests,
			Check: func(t *testing.T, body map[string]any) {
				// Close to the 5 min window (bcrypt makes the attempts take a while).
				assert.Regexp(t, `^try again in (29\d|300) seconds$`, body["detail"])
			},
		})

		utils.RunHandlerTests(t, http.MethodPost, "/", h.SignIn, testCases)
	})
}
