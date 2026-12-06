package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestSignUp(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Body: dtos.SignupDTO{
				Email:    "test@gmailcom",
				Password: "13",
				Age:      1,
			},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc: "email already taken",
			Body: dtos.SignupDTO{
				Email:    utils.UserAdmin.Email,
				Password: "password",
				Username: "Zaphkiel 33",
				Age:      24,
			},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "sign up success",
			Body: dtos.SignupDTO{
				Email:    "juan@testing.com",
				Password: "juan1234",
				Username: "Juan Gonzales",
				Age:      18,
			},
			WantStatus: http.StatusCreated,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, domain.UserRole, data["role"], "new users should be normal users")
				assert.Empty(t, data["password"], "password should be hidden")
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.SignUp, testCases)
}
