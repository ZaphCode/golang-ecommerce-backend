package address

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
)

func TestDeleteAddress(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid address id",
			Path:       "/kfad",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "missing auth user data",
			Path:       "/" + utils.AddrExp1.ID.String(),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "address not found",
			Path:       "/" + uuid.New().String(),
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "user is not the owner",
			Path:       "/" + utils.AddrExp2.ID.String(),
			Locals:     authAs(utils.UserExp2),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "delete address success",
			Path:       "/" + utils.AddrExp1.ID.String(),
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusOK,
		},
	}

	utils.RunHandlerTests(t, http.MethodDelete, "/:id", h.DeleteAddress, testCases)
}
