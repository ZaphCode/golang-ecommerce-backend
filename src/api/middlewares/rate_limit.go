package middlewares

import (
	"strings"
	"time"

	"github.com/ZaphCode/clean-arch/src/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RateLimit describes how many requests a client (identified by its IP) can
// make in a time window. The window slides: the count is weighted between the
// previous and the current window, so a client can't send 2x Max requests by
// bursting right before and right after a window resets.
type RateLimit struct {
	// Name identifies the policy. It prefixes the storage keys, so policies
	// never share counters even if they use the same storage.
	Name string

	// Max number of requests allowed per Window.
	Max int

	// Window is the duration of the time window.
	Window time.Duration

	// OnlyFailed counts only the requests that end with a status >= 400.
	// Useful for sign in: legit users log in once, brute force fails a lot.
	OnlyFailed bool

	// Skip, if set, excludes the requests it returns true for.
	Skip func(c *fiber.Ctx) bool
}

//* Policies

var (
	// GlobalRateLimit applies to every route. It's generous: it only stops
	// clients flooding the API, not normal usage.
	GlobalRateLimit = RateLimit{
		Name:   "global",
		Max:    120,
		Window: time.Minute,
		Skip: func(c *fiber.Ctx) bool {
			p := c.Path()
			return p == "/api/health" || strings.HasPrefix(p, "/docs")
		},
	}

	// SignInRateLimit stops one IP from trying passwords on many accounts:
	// 20 failed attempts per 15 minutes. Successful sign ins don't count.
	// Each account also has its own, stricter limit (domain.LoginMaxAttempts);
	// this one is looser because several users can share an IP (office, NAT).
	SignInRateLimit = RateLimit{
		Name:       "signin",
		Max:        20,
		Window:     15 * time.Minute,
		OnlyFailed: true,
	}

	// SignUpRateLimit stops mass account creation.
	SignUpRateLimit = RateLimit{
		Name:   "signup",
		Max:    5,
		Window: time.Hour,
	}

	// ForgotPasswordRateLimit stops using the endpoint to spam emails.
	ForgotPasswordRateLimit = RateLimit{
		Name:   "forgot-password",
		Max:    3,
		Window: 15 * time.Minute,
	}

	// ResetPasswordRateLimit slows down guessing reset tokens.
	ResetPasswordRateLimit = RateLimit{
		Name:   "reset-password",
		Max:    5,
		Window: 15 * time.Minute,
	}
)

//* Middleware

// NewRateLimiter creates a middleware that enforces rl per client IP. When the
// limit is exceeded it answers 429 with a Retry-After header (seconds).
//
// Counters live in memory, per process. If you run several instances behind a
// load balancer, pass a shared storage (e.g. Redis) through limiter.Config.Storage.
func NewRateLimiter(rl RateLimit) fiber.Handler {
	h := utils.Handler{}

	return limiter.New(limiter.Config{
		Next:                   rl.Skip,
		Max:                    rl.Max,
		Expiration:             rl.Window,
		SkipSuccessfulRequests: rl.OnlyFailed,
		LimiterMiddleware:      limiter.SlidingWindow{},
		KeyGenerator: func(c *fiber.Ctx) string {
			return rl.Name + ":" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return h.RespErr(c, fiber.StatusTooManyRequests,
				"too many requests",
				"try again in "+c.GetRespHeader(fiber.HeaderRetryAfter)+" seconds",
			)
		},
	})
}
