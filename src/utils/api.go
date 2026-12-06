package utils

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

//* Constants

const (
	StatusOK       = "success"
	StatusErr      = "failure"
	AccessTokenExp = time.Minute * 5
	RequestTimeout = time.Second * 10

	// Keys of the values stored with fiber's c.Locals().
	LocalUserData   = "user-data"   // *auth.Claims, set by AuthMiddleware.AuthRequired
	LocalCustomerID = "customer-id" // string, set by PaymentMiddleware.CustomerIDRequired
)

//* Responses

type RespOK struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type RespErr struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	Errors  error  `json:"errors,omitempty"`
}

//* Handler

// Handler holds the response helpers shared by every handler and middleware.
// Embed it to get RespOK, RespErr and RespValErr.
type Handler struct{}

func (Handler) RespOK(c *fiber.Ctx, code int, msg string, data ...any) error {
	res := RespOK{
		Status:  StatusOK,
		Message: msg,
	}

	if len(data) >= 1 {
		res.Data = data[0]
	}

	return c.Status(code).JSON(res)
}

func (Handler) RespErr(c *fiber.Ctx, code int, msg string, detail ...string) error {
	res := RespErr{
		Status:  StatusErr,
		Message: msg,
	}

	if len(detail) >= 1 {
		res.Detail = detail[0]
	}

	return c.Status(code).JSON(res)
}

func (Handler) RespValErr(c *fiber.Ctx, code int, msg string, errors error) error {
	res := RespErr{
		Status:  StatusErr,
		Message: msg,
		Errors:  errors,
	}

	return c.Status(code).JSON(res)
}

// RespInternalErr logs err and answers a 500 with a generic detail, so
// internal errors (Firestore, crypto, Stripe...) never reach the client.
func (h Handler) RespInternalErr(c *fiber.Ctx, msg string, err error) error {
	log.Printf("[%s %s] %s: %v", c.Method(), c.Path(), msg, err)
	return h.RespErr(c, fiber.StatusInternalServerError, msg, "something went wrong")
}

type Headers map[string]string
