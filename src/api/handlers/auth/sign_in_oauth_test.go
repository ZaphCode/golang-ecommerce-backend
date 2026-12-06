package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
)

// The success path exchanges the code with the real provider APIs,
// so only the request validation is tested here.
func TestSignInWihOAuth(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing oauth code",
			Path:       "/google",
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "invalid oauth provider",
			Path:       "/facebook?code=abc",
			WantStatus: http.StatusNotAcceptable,
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/:provider", h.SignInWihOAuth, testCases)
}
