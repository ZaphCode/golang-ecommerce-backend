package address

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUpdateAddress(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid address id",
			Path:       "/kfad",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "unprocessable body",
			Path:       "/" + utils.AddrExp1.ID.String(),
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Path: "/" + utils.AddrExp1.ID.String(),
			Body: dtos.UpdateAddressDTO{
				Name:       "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				PostalCode: "tacos",
			},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "address not found",
			Path:       "/" + uuid.New().String(),
			Body:       dtos.UpdateAddressDTO{},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user is not the owner",
			Path:       "/" + utils.AddrExp1.ID.String(),
			Body:       dtos.UpdateAddressDTO{Country: "México"},
			Locals:     authAs(utils.UserExp2),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc: "update address success",
			Path: "/" + utils.AddrExp2.ID.String(),
			Body: dtos.UpdateAddressDTO{
				Country: "México",
				State:   "Baja California Sur",
			},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, "México", data["country"])
				assert.Equal(t, utils.AddrExp2.City, data["city"], "fields not sent should not change")
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPut, "/:id", h.UpdateAddress, testCases)
}
