package order

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetOrderById(t *testing.T) {
	h := newTestHandler()

	path := "/" + utils.OrderExp1.ID.String()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid order id",
			Path:       "/asdf",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "missing auth user data",
			Path:       path,
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "order not found",
			Path:       "/" + uuid.New().String(),
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusNotFound,
		},
		{
			Desc:       "order of another user",
			Path:       path,
			Locals:     authAs(utils.UserExp2),
			WantStatus: http.StatusNotFound,
		},
		{
			Desc:       "get detailed order success",
			Path:       path,
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)

				addr, ok := data["address"].(map[string]any)
				assert.True(t, ok, "address should be loaded")
				assert.Equal(t, utils.AddrExp1.ID.String(), addr["id"])

				prods, ok := data["products"].([]any)
				assert.True(t, ok, "products should be loaded")
				assert.Len(t, prods, 1)
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/:id", h.GetOrderById, testCases)
}
