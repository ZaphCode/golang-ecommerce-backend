package category

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
)

func TestDeleteCategory(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid category id",
			Path:       "/dafadf",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "category not found",
			Path:       "/" + uuid.New().String(),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "category with related products",
			Path:       "/" + utils.CategoryExp3.ID.String(),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "delete category success",
			Path:       "/" + utils.CategoryExp1.ID.String(),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodDelete, "/:id", h.DeleteCategory, testCases)
}
