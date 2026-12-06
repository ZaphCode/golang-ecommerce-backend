package product

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
)

func TestDeleteProduct(t *testing.T) {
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
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "delete product success",
			Path:       "/" + utils.ProductExp1.ID.String(),
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "product already deleted",
			Path:       "/" + utils.ProductExp1.ID.String(),
			WantStatus: http.StatusInternalServerError,
		},
	}

	utils.RunHandlerTests(t, http.MethodDelete, "/:id", h.DeleteProduct, testCases)
}
