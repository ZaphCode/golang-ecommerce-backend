package product

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestGetProduct(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid product id",
			Path:       "/dafadf",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "product not found",
			Path:       "/" + uuid.New().String(),
			WantStatus: http.StatusNotFound,
		},
		{
			Desc:       "get product success",
			Path:       "/" + utils.ProductExpToDev1.ID.String(),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.Equal(t, utils.ProductExpToDev1.Name, utils.RespData(t, body)["name"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/:id", h.GetProduct, testCases)
}
