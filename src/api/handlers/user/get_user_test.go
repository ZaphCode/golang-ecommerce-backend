package user

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetUser(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid user id",
			Path:       "/dafadf",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "user not found",
			Path:       "/" + uuid.New().String(),
			WantStatus: http.StatusNotFound,
		},
		{
			Desc:       "get user success",
			Path:       "/" + utils.UserExp1.ID.String(),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, utils.UserExp1.Email, data["email"])
				assert.Empty(t, data["password"], "password should be hidden")
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/:id", h.GetUser, testCases)
}
