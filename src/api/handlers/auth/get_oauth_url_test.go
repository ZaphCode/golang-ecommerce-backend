package auth

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetOAuthUrl(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid oauth provider",
			Path:       "/facebook",
			WantStatus: http.StatusBadRequest,
		},
	}

	for _, provider := range auth.GetOAuthProviders() {
		testCases = append(testCases, utils.HandlerTestCase{
			Desc:       provider + " url success",
			Path:       "/" + provider,
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.NotEmpty(t, body["data"])
			},
		})
	}

	utils.RunHandlerTests(t, http.MethodGet, "/:provider", h.GetOAuthUrl, testCases)
}
