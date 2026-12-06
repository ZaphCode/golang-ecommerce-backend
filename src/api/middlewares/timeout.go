package middlewares

import (
	"context"
	"errors"
	"time"

	"github.com/ZaphCode/clean-arch/src/api/shared"
	"github.com/gofiber/fiber/v2"
)

// RequestTimeout attaches a context with a deadline to every request
// (read it in handlers with c.UserContext()). Services and repositories that
// receive that context stop their work (Firestore queries, HTTP calls, Stripe
// requests...) once the deadline passes.
//
// If the deadline was exceeded, the response is replaced by a 504 so the client
// gets a consistent error no matter how the handler reported the failure.
func RequestTimeout(d time.Duration) fiber.Handler {
	responder := shared.Responder{}

	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), d)
		defer cancel()

		c.SetUserContext(ctx)

		err := c.Next()

		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return responder.RespErr(c, fiber.StatusGatewayTimeout,
				"request timeout",
				"the request took longer than "+d.String(),
			)
		}

		return err
	}
}
