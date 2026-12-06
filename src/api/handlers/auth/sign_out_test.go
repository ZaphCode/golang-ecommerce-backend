package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
)

func TestSignOut(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "sign out success",
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.SignOut, testCases)
}
