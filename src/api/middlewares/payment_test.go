package middlewares

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/config"
	"github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/payment"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Only the cases that don't create Stripe customers are tested here
// (UserExp1 already has a customer id).
func TestCustomerIDRequired(t *testing.T) {
	usrRepo := user.NewMemoryUserRepository(utils.UserExp1)
	m := NewPaymentMiddleware(payment.NewStripePaymentService(config.Get().Stripe.SecretKey, usrRepo))

	unknownUser := utils.UserExp1
	unknownUser.ID = uuid.New()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing auth user data",
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user not found",
			Locals:     authAs(unknownUser),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user with customer id",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				assert.Equal(t, utils.UserExp1.CustomerID, utils.RespData(t, body)["customer_id"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", okHandler, testCases, m.CustomerIDRequired)
}
