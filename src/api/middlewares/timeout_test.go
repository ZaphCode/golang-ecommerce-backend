package middlewares

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestRequestTimeout(t *testing.T) {
	app := fiber.New()
	app.Use(RequestTimeout(50 * time.Millisecond))

	app.Get("/fast", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// Simulates a slow query that respects the request context.
	app.Get("/slow", func(c *fiber.Ctx) error {
		select {
		case <-c.UserContext().Done():
			return c.Status(fiber.StatusInternalServerError).SendString(c.UserContext().Err().Error())
		case <-time.After(time.Second):
			return c.SendStatus(fiber.StatusOK)
		}
	})

	testCases := []struct {
		path       string
		wantStatus int
	}{
		{"/fast", fiber.StatusOK},
		{"/slow", fiber.StatusGatewayTimeout},
	}

	for _, tC := range testCases {
		t.Run(tC.path, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest("GET", tC.path, nil), -1)

			if err != nil {
				t.Fatal(err)
			}

			if res.StatusCode != tC.wantStatus {
				t.Errorf("got status %d, want %d", res.StatusCode, tC.wantStatus)
			}
		})
	}
}
