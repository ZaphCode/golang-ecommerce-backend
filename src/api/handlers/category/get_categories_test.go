package category

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetCategories(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "get all categories",
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.Len(t, body["data"], 3)
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.GetCategories, testCases)
}
