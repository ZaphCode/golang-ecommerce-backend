package category

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateCategory(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc:       "invalid request body",
			Body:       dtos.NewCategoryDTO{Name: "a very very long category name"},
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "category already exists",
			Body:       dtos.NewCategoryDTO{Name: utils.CategoryExp1.Name},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "create category success",
			Body:       dtos.NewCategoryDTO{Name: "toys"},
			WantStatus: http.StatusCreated,
			Check: func(t *testing.T, body map[string]any) {
				assert.Equal(t, "toys", utils.RespData(t, body)["name"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.CreateCategory, testCases)
}
