package card

import (
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/payment"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

type CardHandler struct {
	utils.Handler
	usrSvc domain.UserService
	pmSvc  payment.PaymentService
	vldSvc validation.ValidationService
}

func NewCardHandler(
	usrSvc domain.UserService,
	pmSvc payment.PaymentService,
	vldSvc validation.ValidationService,
) *CardHandler {
	return &CardHandler{
		usrSvc: usrSvc,
		pmSvc:  pmSvc,
		vldSvc: vldSvc,
	}
}
