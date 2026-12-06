package user

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/google/uuid"
)

func TestDeleteUser(t *testing.T) {
	h := newTestHandler()

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "invalid user id",
			Path:       "/dafadf",
			WantStatus: http.StatusNotAcceptable,
		},
		{
			Desc:       "user not found",
			Path:       "/" + uuid.New().String(),
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "delete user success",
			Path:       "/" + utils.UserExp2.ID.String(),
			WantStatus: http.StatusOK,
		},
		{
			Desc:       "user already deleted",
			Path:       "/" + utils.UserExp2.ID.String(),
			WantStatus: http.StatusInternalServerError,
		},
	}

	utils.RunHandlerTests(t, http.MethodDelete, "/:id", h.DeleteUser, testCases)
}
