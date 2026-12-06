package order

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateOrder(t *testing.T) {
	h := newTestHandler()

	newPM := utils.NewTestPaymentMethod(t, utils.StripeTokenMastercard)
	savedPM := utils.NewSavedTestPaymentMethod(t, utils.StripeTokenVisa, utils.UserExp1.CustomerID)

	products := []domain.OrderProduct{
		{ID: utils.ProductExp1.ID, Quantity: 2},
		{ID: utils.ProductExpToDev1.ID, Quantity: 3},
	}

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "missing auth user data and customer id",
			Body:       dtos.NewOrderDTO{PaymentID: newPM, AddressID: utils.AddrExp1.ID, Products: products},
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "unprocessable body",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc:       "invalid body (empty)",
			Body:       dtos.NewOrderDTO{},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc: "products do not exist",
			Body: dtos.NewOrderDTO{
				PaymentID: newPM,
				AddressID: utils.AddrExp1.ID,
				Products: []domain.OrderProduct{
					{ID: utils.AddrExp1.ID, Quantity: 13},
				},
			},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "address does not exist",
			Body:       dtos.NewOrderDTO{PaymentID: newPM, AddressID: utils.UserAdmin.ID, Products: products},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "invalid payment method",
			Body:       dtos.NewOrderDTO{PaymentID: "adsfadf", AddressID: utils.AddrExp1.ID, Products: products},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "card saved by another customer",
			Body:       dtos.NewOrderDTO{PaymentID: savedPM, AddressID: utils.AddrExp1.ID, Products: products},
			Locals:     authWithCustomer(utils.UserExp1, "cus_NomqrSHuyzac8E"),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "create order success with new card",
			Body:       dtos.NewOrderDTO{PaymentID: newPM, AddressID: utils.AddrExp1.ID, Products: products},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, utils.UserExp1.ID.String(), data["user_id"])
				assert.Equal(t, domain.StatusProcessing, data["status"])
				assert.NotZero(t, data["amount"])
			},
		},
		{
			Desc:       "create order success with saved card",
			Body:       dtos.NewOrderDTO{PaymentID: savedPM, AddressID: utils.AddrExp1.ID, Products: products},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.CreateOrder, testCases)
}
