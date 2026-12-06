package address

import (
	"github.com/ZaphCode/clean-arch/src/domain"
	addressRepo "github.com/ZaphCode/clean-arch/src/repositories/address"
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/auth"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// newTestHandler returns an AddressHandler backed by fresh in-memory repositories,
// so every test starts from the same data.
//
// AddrExp1 and AddrExp2 belong to UserExp1; UserExp2 has no addresses.
func newTestHandler() *AddressHandler {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)
	addrRepo := addressRepo.NewMemoryAddressRepository(utils.AddrExp1, utils.AddrExp2)

	usrSvc := core.NewUserService(usrRepo)

	return NewAddressHandler(
		usrSvc,
		core.NewAddressService(addrRepo, usrRepo),
		validation.NewValidationService(),
	)
}

// authAs fakes the locals set by AuthMiddleware.AuthRequired for usr.
func authAs(usr domain.User) map[string]any {
	return map[string]any{
		utils.LocalUserData: &auth.Claims{ID: usr.ID, Role: usr.Role},
	}
}
