package card

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
)

func TestGetUserCards(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing customer id",
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "get customer cards success",
			Locals:     withCustomer(utils.UserExp1.CustomerID),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodGet, "/", h.GetUserCards, testCases)
}
