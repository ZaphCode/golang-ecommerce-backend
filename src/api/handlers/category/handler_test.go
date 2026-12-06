package category

import (
	"github.com/ZaphCode/clean-arch/src/repositories/category"
	"github.com/ZaphCode/clean-arch/src/repositories/product"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// newTestHandler returns a CategoryHandler backed by fresh in-memory repositories,
// so every test starts from the same data.
//
// CategoryExp3 ("clothes") has a related product (ProductExp1), the others don't.
func newTestHandler() *CategoryHandler {
	prodRepo := product.NewMemoryProductRepository(utils.ProductExp1)
	catRepo := category.NewMemoryCategoryRepository(utils.CategoryExp1, utils.CategoryExp2, utils.CategoryExp3)

	return NewCategoryHandler(
		core.NewProductService(prodRepo, catRepo),
		core.NewCategoryService(catRepo, prodRepo),
		validation.NewValidationService(),
	)
}
