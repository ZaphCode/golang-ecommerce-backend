package middlewares

import (
	"errors"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/payment"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/gofiber/fiber/v2"
)

type PaymentMiddleware struct {
	utils.Handler
	paymSvc payment.PaymentService
}

func NewPaymentMiddleware(
	paymSvc payment.PaymentService,
) *PaymentMiddleware {
	return &PaymentMiddleware{
		paymSvc: paymSvc,
	}
}

func (m *PaymentMiddleware) CustomerIDRequired(c *fiber.Ctx) error {
	ud, ok := c.Locals(utils.LocalUserData).(*auth.Claims)

	if !ok {
		return m.RespErr(c, 500, "parsing user claims error")
	}

	cusID, err := m.paymSvc.GetOrCreateCustomerID(c.UserContext(), ud.ID)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			return m.RespErr(c, 404, "user not found")
		default:
			return m.RespInternalErr(c, "error getting customer id", err)
		}
	}

	c.Locals(utils.LocalCustomerID, cusID)

	return c.Next()
}
