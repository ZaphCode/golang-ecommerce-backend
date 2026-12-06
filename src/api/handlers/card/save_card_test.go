package card

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
)

func TestSaveUserCard(t *testing.T) {
	h := newTestHandler()

	pmID := utils.NewTestPaymentMethod(t, utils.StripeTokenMastercard)

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing customer id",
			Body:       dtos.SaveCardDTO{PaymentID: pmID},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "unprocessable body",
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc:       "invalid payment method",
			Body:       dtos.SaveCardDTO{PaymentID: "adsfads"},
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "save card success",
			Body:       dtos.SaveCardDTO{PaymentID: pmID},
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.SaveUserCard, testCases)
}
