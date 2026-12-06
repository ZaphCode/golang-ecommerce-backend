package user

import (
	userRepo "github.com/ZaphCode/clean-arch/src/repositories/user"
	"github.com/ZaphCode/clean-arch/src/services/core"
	"github.com/ZaphCode/clean-arch/src/services/validation"
	"github.com/ZaphCode/clean-arch/src/utils"
)

// newTestHandler returns a UserHandler backed by fresh in-memory repositories,
// so every test starts from the same data.
func newTestHandler() *UserHandler {
	usrRepo := userRepo.NewMemoryUserRepository(utils.UserAdmin, utils.UserExp1, utils.UserExp2)

	return NewUserHandler(
		core.NewUserService(usrRepo),
		validation.NewValidationService(),
	)
}
