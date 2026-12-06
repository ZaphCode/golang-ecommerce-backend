package auth

import (
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/email"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

type AuthHandler struct {
	utils.Handler
	usrSvc   domain.UserService
	resetSvc domain.PasswordResetService
	emailSvc email.EmailService
	jwtSvc   auth.JWTService
	vldSvc   validation.ValidationService
}

func NewAuthHandler(
	usrSvc domain.UserService,
	resetSvc domain.PasswordResetService,
	emailSvc email.EmailService,
	jwtSvc auth.JWTService,
	vldSvc validation.ValidationService,
) *AuthHandler {
	return &AuthHandler{
		usrSvc:   usrSvc,
		resetSvc: resetSvc,
		emailSvc: emailSvc,
		jwtSvc:   jwtSvc,
		vldSvc:   vldSvc,
	}
}
