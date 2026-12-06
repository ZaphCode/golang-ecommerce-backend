package card

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
)

func TestRemoveUserCard(t *testing.T) {
	h := newTestHandler()

	pmID := utils.NewSavedTestPaymentMethod(t, utils.StripeTokenVisa, utils.UserExp1.CustomerID)

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing customer id",
			Path:       "/" + pmID,
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "invalid payment method",
			Path:       "/adsfads",
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "remove card success",
			Path:       "/" + pmID,
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "card already removed",
			Path:       "/" + pmID,
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusInternalServerError,
		},
	}

	utils.RunHandlerTests(t, http.MethodDelete, "/:id", h.RemoveUserCard, testCases)
}
