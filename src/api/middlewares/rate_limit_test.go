package middlewares

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestNewRateLimiter(t *testing.T) {
	newApp := func(rl RateLimit) *fiber.App {
		app := fiber.New()
		app.Use(NewRateLimiter(rl))
		app.Get("/ok", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
		app.Get("/fail", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusUnauthorized) })
		app.Get("/skip", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
		return app
	}

	// do sends n requests to path and returns the status of each one.
	do := func(t *testing.T, app *fiber.App, path string, n int) []int {
		t.Helper()
		codes := make([]int, n)
		for i := range codes {
			res, err := app.Test(httptest.NewRequest("GET", path, nil), -1)
			require.NoError(t, err)
			codes[i] = res.StatusCode
		}
		return codes
	}

	t.Run("blocks after max requests", func(t *testing.T) {
		app := newApp(RateLimit{Name: "test", Max: 3, Window: time.Minute})

		require.Equal(t, []int{200, 200, 200, 429, 429}, do(t, app, "/ok", 5))

		res, err := app.Test(httptest.NewRequest("GET", "/ok", nil), -1)
		require.NoError(t, err)
		require.NotEmpty(t, res.Header.Get(fiber.HeaderRetryAfter))
	})

	t.Run("only failed requests count", func(t *testing.T) {
		app := newApp(RateLimit{Name: "test", Max: 2, Window: time.Minute, OnlyFailed: true})

		require.Equal(t, []int{200, 200, 200, 200}, do(t, app, "/ok", 4))
		require.Equal(t, []int{401, 401, 429}, do(t, app, "/fail", 3))
	})

	t.Run("skipped paths are not limited", func(t *testing.T) {
		app := newApp(RateLimit{
			Name:   "test",
			Max:    1,
			Window: time.Minute,
			Skip:   func(c *fiber.Ctx) bool { return c.Path() == "/skip" },
		})

		require.Equal(t, []int{200, 200, 200}, do(t, app, "/skip", 3))
		require.Equal(t, []int{200, 429}, do(t, app, "/ok", 2))
	})

	t.Run("limiters don't share counters", func(t *testing.T) {
		app := fiber.New()
		app.Get("/a", NewRateLimiter(RateLimit{Name: "a", Max: 1, Window: time.Minute}), func(c *fiber.Ctx) error { return c.SendStatus(200) })
		app.Get("/b", NewRateLimiter(RateLimit{Name: "b", Max: 1, Window: time.Minute}), func(c *fiber.Ctx) error { return c.SendStatus(200) })

		require.Equal(t, []int{200, 429}, do(t, app, "/a", 2))
		require.Equal(t, []int{200, 429}, do(t, app, "/b", 2))
	})
}
