package utils

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestRespInternalErr(t *testing.T) {
	const secret = "rpc error: code = Unavailable desc = projects/shop/databases/(default)"

	handler := func(c *fiber.Ctx) error {
		return Handler{}.RespInternalErr(c, "error getting users", errors.New(secret))
	}

	RunHandlerTests(t, http.MethodGet, "/", handler, []HandlerTestCase{{
		Desc:       "hides the internal error",
		WantStatus: http.StatusInternalServerError,
		Check: func(t *testing.T, body map[string]any) {
			assert.Equal(t, "error getting users", body["message"])
			assert.Equal(t, "something went wrong", body["detail"])
			assert.NotContains(t, fmt.Sprint(body), secret)
		},
	}})
}
