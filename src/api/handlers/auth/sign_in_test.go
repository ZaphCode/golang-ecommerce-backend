package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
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
			Desc:       "user not found",
			Body:       dtos.SigninDTO{Email: "test@gmail.com", Password: "password"},
			WantStatus: http.StatusNotFound,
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
