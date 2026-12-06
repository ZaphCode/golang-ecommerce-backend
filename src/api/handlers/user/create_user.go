package user

import (
	"errors"
	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/gofiber/fiber/v2"
)

// * Create User handler
// @Summary      Create user
// @Description  Create new user
// @Tags         user
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        user_data  body dtos.NewUserDTO true "user data"
// @Success      201  {object}  dtos.UserRespOKDTO
// @Failure      401  {object}  dtos.AuthRespErrDTO
// @Failure      500  {object}  dtos.DetailRespErrDTO
// @Failure      422  {object}  dtos.DetailRespErrDTO
// @Failure      400  {object}  dtos.ValidationRespErrDTO
// @Router       /user/create [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	body := dtos.NewUserDTO{}

	if err := c.BodyParser(&body); err != nil {
		return h.RespErr(c, 422, "error parsing the request body", err.Error())
	}

	if err := h.vldSvc.Validate(&body); err != nil {
		return h.RespValErr(c, 400, "one or more fields are invalid", err)
	}

	user := body.AdaptToUser()

	if err := h.usrSvc.Create(c.UserContext(), &user); err != nil {
		switch {
		case errors.Is(err, domain.ErrAlreadyExists):
			return h.RespErr(c, 409, "email already taken")
		default:
			return h.RespInternalErr(c, "create user error", err)
		}
	}

	return h.RespOK(c, 201, "user created!", user)
}
