package auth

import (
	"context"
	"log"
	"time"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/gofiber/fiber/v2"
)

// forgotPasswordTimeout bounds the background work (DB + SMTP) of a forgot password request.
const forgotPasswordTimeout = 30 * time.Second

// * Forgot password handler
// @Summary      Forgot password
// @Description  Send a reset code to the email. It always answers 200, so it doesn't reveal which emails are registered.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dtos.ForgotPasswordDTO true "User email"
// @Success      200  {object}  dtos.RespOKDTO
// @Failure      422  {object}  dtos.DetailRespErrDTO
// @Failure      400  {object}  dtos.ValidationRespErrDTO
// @Router       /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	body := dtos.ForgotPasswordDTO{}

	if err := c.BodyParser(&body); err != nil {
		return h.RespErr(c, 422, "error parsing the request body", err.Error())
	}

	if err := h.vldSvc.Validate(&body); err != nil {
		return h.RespValErr(c, 400, "one or more fields are invalid", err)
	}

	// In the background: the response time and status must be the same whether
	// the email exists or not, and the request context ends with the response.
	go func(email string) {
		ctx, cancel := context.WithTimeout(context.Background(), forgotPasswordTimeout)
		defer cancel()

		if err := h.resetSvc.RequestReset(ctx, email); err != nil {
			log.Printf("forgot password: %s", err)
		}
	}(body.Email)

	return h.RespOK(c, 200, "if the email is registered, you will receive a code")
}
