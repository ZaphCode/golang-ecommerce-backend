package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetAuthUser(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing auth user data",
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "get auth user success",
			Locals:     authAs(utils.UserAdmin),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, utils.UserAdmin.Email, data["email"])
				assert.Empty(t, data["password"], "password should be hidden")
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.GetAuthUser, testCases)
}
