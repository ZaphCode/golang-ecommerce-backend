package user

import (
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

type UserHandler struct {
	utils.Handler
	usrSvc domain.UserService
	vldSvc validation.ValidationService
}

func NewUserHandler(
	usrSvc domain.UserService,
	vldSvc validation.ValidationService,
) *UserHandler {
	return &UserHandler{
		usrSvc: usrSvc,
		vldSvc: vldSvc,
	}
}
