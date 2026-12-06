package user

import "github.com/gofiber/fiber/v2"

// * Get Users handler
// @Summary      Get users
// @Description  Get all users
// @Tags         user
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dtos.UsersRespOKDTO
// @Failure      500  {object}  dtos.DetailRespErrDTO
// @Router       /user/all [get]
func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	users, err := h.usrSvc.GetAll(c.UserContext())

	if err != nil {
		return h.RespInternalErr(c, "error getting users", err)
	}

	return h.RespOK(c, 200, "all users", users)
}
