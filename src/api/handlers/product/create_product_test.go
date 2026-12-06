package product

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateProduct(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Body: dtos.NewProductDTO{
				Price:        0,
				DiscountRate: 120,
			},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc: "category does not exist",
			Body: dtos.NewProductDTO{
				Category:     "toys",
				Name:         "Woody toy story",
				Description:  "Best toy ever",
				ImagesUrl:    []string{"https://toy.com/woody"},
				Tags:         []string{"toys"},
				Price:        14,
				DiscountRate: 10,
			},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "create product success",
			Body: dtos.NewProductDTO{
				Category:     utils.CategoryExp1.Name,
				Name:         "Logitech g613",
				Description:  "Best cheap headsets",
				ImagesUrl:    []string{"https://logi.com/headsets"},
				Tags:         []string{"headsets", "tech"},
				Price:        1400,
				DiscountRate: 0,
			},
			WantStatus: http.StatusCreated,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, "Logitech g613", data["name"])
				assert.NotEmpty(t, data["id"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.CreateProduct, testCases)
}
