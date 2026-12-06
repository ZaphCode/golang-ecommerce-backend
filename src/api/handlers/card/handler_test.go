package card

import (
	"os"
	"testing"

	"github.com/ZaphCode/clean-arch/config"
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/payment"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// Card handlers use the Stripe API in test mode: the secret key comes from the config.
func TestMain(m *testing.M) {
	config.MustLoadConfig("../../../../config")
	os.Exit(m.Run())
}

// newTestHandler returns a CardHandler backed by fresh in-memory repositories
// and the real Stripe service (test mode).
func newTestHandler() *CardHandler {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)

	return NewCardHandler(
		core.NewUserService(usrRepo),
		payment.NewStripePaymentService(config.Get().Stripe.SecretKey, usrRepo),
		validation.NewValidationService(),
	)
}

// withCustomer fakes the locals set by PaymentMiddleware.CustomerIDRequired.
func withCustomer(cusID string) map[string]any {
	return map[string]any{utils.LocalCustomerID: cusID}
}
