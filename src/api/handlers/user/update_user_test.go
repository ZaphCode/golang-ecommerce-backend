package user

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUpdateUser(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid user id",
			Path:       "/wakawakweheh",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "unprocessable body",
			Path:       "/" + utils.UserExp2.ID.String(),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Path: "/" + utils.UserExp1.ID.String(),
			Body: dtos.UpdateUserDTO{
				Username: "Fizz bar",
				Age:      utils.PTR[uint16](12),
				Role:     "helper",
			},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "user not found",
			Path:       "/" + uuid.New().String(),
			Body:       dtos.UpdateUserDTO{Username: "Fizz bar"},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "update user success",
			Path: "/" + utils.UserExp1.ID.String(),
			Body: dtos.UpdateUserDTO{
				Role:          "moderator",
				Username:      "Fizz bar",
				VerifiedEmail: utils.PTR(false),
			},
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, "Fizz bar", data["username"])
				assert.Equal(t, "moderator", data["role"])
				assert.Equal(t, false, data["verified_email"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPut, "/:id", h.UpdateUser, testCases)
}
