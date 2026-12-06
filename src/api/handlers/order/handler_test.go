package order

import (
	"os"
	"testing"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/domain"
	addressRepo "github.com/ZaphCode/clean-arch/src/repositories/address"
	categoryRepo "github.com/ZaphCode/clean-arch/src/repositories/category"
	orderRepo "github.com/ZaphCode/clean-arch/src/repositories/order"
	productRepo "github.com/ZaphCode/clean-arch/src/repositories/product"
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/payment"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// Creating orders charges through the Stripe API in test mode:
// the secret key comes from the config.
func TestMain(m *testing.M) {
	config.MustLoadConfig("../../../../config")
	os.Exit(m.Run())
}

// newTestHandler returns an OrderHandler backed by fresh in-memory repositories
// and the real Stripe service (test mode).
//
// OrderExp1 belongs to UserExp1; UserExp2 has no orders.
func newTestHandler() *OrderHandler {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)
	prodRepo := productRepo.NewMemoryProductRepository(utils.ProductExp1, utils.ProductExpToDev1)
	catRepo := categoryRepo.NewMemoryCategoryRepository(utils.CategoryExp1, utils.CategoryExp2, utils.CategoryExp3)
	addrRepo := addressRepo.NewMemoryAddressRepository(utils.AddrExp1, utils.AddrExp2)
	ordRepo := orderRepo.NewMemoryOrderRepository(utils.OrderExp1)

	return NewOrderHandler(
		core.NewUserService(usrRepo),
		core.NewOrderService(ordRepo, addrRepo, prodRepo),
		core.NewProductService(prodRepo, catRepo),
		payment.NewStripePaymentService(config.Get().Stripe.SecretKey, usrRepo),
		validation.NewValidationService(),
	)
}

// authAs fakes the locals set by AuthMiddleware.AuthRequired and
// PaymentMiddleware.CustomerIDRequired for usr.
func authAs(usr domain.User) map[string]any {
	return authWithCustomer(usr, usr.CustomerID)
}

// authWithCustomer is like authAs but with a custom customer id.
func authWithCustomer(usr domain.User, cusID string) map[string]any {
	return map[string]any{
		utils.LocalUserData:   &auth.Claims{ID: usr.ID, Role: usr.Role},
		utils.LocalCustomerID: cusID,
	}
}
