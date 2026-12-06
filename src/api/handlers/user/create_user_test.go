package user

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateUser(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Body: dtos.NewUserDTO{
				Email:         "omar#gmail.com",
				VerifiedEmail: true,
				Role:          "seller",
				Password:      "abc",
				ImageUrl:      "a",
			},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc: "email already taken",
			Body: dtos.NewUserDTO{
				Username: "juan camanei",
				Email:    utils.UserExp1.Email,
				Password: "password12345",
				Role:     "user",
				Age:      23,
			},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "create user success",
			Body: dtos.NewUserDTO{
				Username: "Gavino",
				Email:    "gabi@hotmail.com.mx",
				Password: "contrasenauwu",
				Role:     "moderator",
				Age:      25,
			},
			WantStatus: http.StatusCreated,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, "gabi@hotmail.com.mx", data["email"])
				assert.Empty(t, data["password"], "password should be hidden")
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.CreateUser, testCases)
}
