package product

import (
	"github.com/ZaphCode/clean-arch/src/repositories/category"
	"github.com/ZaphCode/clean-arch/src/repositories/product"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// newTestHandler returns a ProductHandler backed by fresh in-memory repositories,
// so every test starts from the same data.
func newTestHandler() *ProductHandler {
	prodRepo := product.NewMemoryProductRepository(utils.ProductExp1, utils.ProductExp2, utils.ProductExpToDev1)
	catRepo := category.NewMemoryCategoryRepository(utils.CategoryExp1, utils.CategoryExp2, utils.CategoryExp3)

	return NewProductHandler(
		core.NewProductService(prodRepo, catRepo),
		core.NewCategoryService(catRepo, prodRepo),
		validation.NewValidationService(),
	)
}
