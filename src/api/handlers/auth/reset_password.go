package auth

import (
	"errors"
	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/domain"
	"github.com/gofiber/fiber/v2"
)

// * Reset password handler
// @Summary      Reset password
// @Description  Set a new password using the code sent by email
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dtos.ResetPasswordDTO true "Email, code and new password"
// @Success      200  {object}  dtos.RespOKDTO
// @Failure      422  {object}  dtos.DetailRespErrDTO
// @Failure      400  {object}  dtos.ValidationRespErrDTO
// @Failure      400  {object}  dtos.RespErrDTO
// @Failure      429  {object}  dtos.RespErrDTO
// @Failure      500  {object}  dtos.DetailRespErrDTO
// @Router       /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	body := dtos.ResetPasswordDTO{}

	if err := c.BodyParser(&body); err != nil {
		return h.RespErr(c, 422, "error parsing the request body", err.Error())
	}

	if err := h.vldSvc.Validate(&body); err != nil {
		return h.RespValErr(c, 400, "one or more fields are invalid", err)
	}

	err := h.resetSvc.ResetPassword(c.UserContext(), body.Email, body.Code, body.Password)

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCode):
			return h.RespErr(c, 400, "invalid or expired code")
		case errors.Is(err, domain.ErrTooManyAttempts):
			return h.RespErr(c, 429, "too many attempts, request a new code")
		default:
			return h.RespInternalErr(c, "error resetting password", err)
		}
	}

	return h.RespOK(c, 200, "password updated successfully")
}
