package address

import (
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

type AddressHandler struct {
	utils.Handler
	usrSvc  domain.UserService
	addrSvc domain.AddressService
	vldSvc  validation.ValidationService
}

func NewAddressHandler(
	usrSvc domain.UserService,
	addrSvc domain.AddressService,
	vldSvc validation.ValidationService,
) *AddressHandler {
	return &AddressHandler{
		usrSvc:  usrSvc,
		addrSvc: addrSvc,
		vldSvc:  vldSvc,
	}
}
