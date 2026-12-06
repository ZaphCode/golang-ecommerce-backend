package product

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
)

func TestUpdateProduct(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid product id",
			Path:       "/wakawakweheh",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "unprocessable body",
			Path:       "/" + utils.ProductExp2.ID.String(),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Path: "/" + utils.ProductExp2.ID.String(),
			Body: dtos.UpdateProductDTO{
				Category:     " a ",
				DiscountRate: utils.PTR[int64](200),
				ImagesUrl:    []string{"A"},
			},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "product not found",
			Path:       "/" + uuid.New().String(),
			Body:       dtos.UpdateProductDTO{DiscountRate: utils.PTR[int64](10)},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "category to update does not exist",
			Path:       "/" + utils.ProductExp2.ID.String(),
			Body:       dtos.UpdateProductDTO{Category: "toys"},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "update product success",
			Path: "/" + utils.ProductExpToDev1.ID.String(),
			Body: dtos.UpdateProductDTO{
				Category:     utils.CategoryExp3.Name,
				Price:        utils.PTR[int64](1500),
				DiscountRate: utils.PTR[int64](12),
			},
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodPut, "/:id", h.UpdateProduct, testCases)
}
