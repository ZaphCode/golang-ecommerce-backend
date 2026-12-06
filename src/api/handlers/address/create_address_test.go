package address

import (
	"net/http"
	"testing"

	"github.com/ZaphCode/clean-arch/src/api/dtos"
	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestCreateAddress(t *testing.T) {
	h := newTestHandler()

	validBody := dtos.NewAddressDTO{
		Name:       "CSL main house",
		City:       "Cabo San Lucas",
		Country:    "Mexico",
		PostalCode: "23473",
		Line1:      "Calle ballena",
		Line2:      "Calle pargo",
		State:      "BCS",
	}

	testCases := []utils.HandlerTestCase{
		{
			Desc:       "unprocessable body",
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusUnprocessableEntity,
		},
		{
			Desc: "invalid request body",
			Body: dtos.NewAddressDTO{
				Name:       "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				PostalCode: "tacos",
				Line1:      "calle uwu",
			},
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusBadRequest,
		},
		{
			Desc:       "missing auth user data",
			Body:       validBody,
			WantStatus: http.StatusInternalServerError,
		},
		{
			Desc:       "create address success",
			Body:       validBody,
			Locals:     authAs(utils.UserExp1),
			WantStatus: http.StatusCreated,
			Check: func(t *testing.T, body map[string]any) {
				data := utils.RespData(t, body)
				assert.Equal(t, utils.UserExp1.ID.String(), data["user_id"])
				assert.Equal(t, validBody.Name, data["name"])
			},
		},
	}

	utils.RunHandlerTests(t, http.MethodPost, "/", h.CreateAddress, testCases)
}
