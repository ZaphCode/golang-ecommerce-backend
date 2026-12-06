package order

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetUserOrders(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing auth user data",
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user with orders",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.Len(t, body["data"], 1)
			},
		},
		{
			Desc:       "user without orders",
			Locals:     authAs(utils.UserExp2),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.Empty(t, body["data"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.GetOrders, testCases)
}
