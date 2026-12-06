package utils

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v74"
	"github.com/stripe/stripe-go/v74/paymentmethod"
)

// Helpers for tests. The fake data they use lives in fake_data.go.

//* Handlers

// HandlerTestCase is one request made against a single handler.
type HandlerTestCase struct {
	Desc string

	// Path is the request path, matched against the route given to
	// RunHandlerTests (e.g. "/"+id.String() for the route "/:id"). Defaults to "/".
	Path string

	// Body is sent as JSON when not nil (Content-Type is set automatically).
	// Leave it nil to test unprocessable bodies.
	Body any

	Headers Headers

	// Locals are set with c.Locals before the middlewares and the handler run.
	// Use them to fake what other middlewares would set, e.g. LocalUserData.
	Locals map[string]any

	WantStatus int

	// Check runs extra assertions on the decoded JSON response. Optional.
	Check func(t *testing.T, body map[string]any)

	// ShowResp logs the response body.
	ShowResp bool
}

// RunHandlerTests runs every test case as a subtest. Each case gets a fresh fiber
// app with only this route mounted (method + route -> middlewares -> handler),
// so endpoints are tested in isolation from the rest of the API.
//
// Besides the status code, it checks that the response is JSON and that its
// "status" field is StatusOK for codes < 400 and StatusErr otherwise.
func RunHandlerTests(
	t *testing.T,
	method, route string,
	handler fiber.Handler,
	testCases []HandlerTestCase,
	middlewares ...fiber.Handler,
) {
	t.Helper()

	for _, tC := range testCases {
		t.Run(tC.Desc, func(t *testing.T) {
			app := fiber.New()

			handlers := append([]fiber.Handler{withLocals(tC.Locals)}, middlewares...)
			handlers = append(handlers, handler)

			app.Add(method, route, handlers...)

			path := tC.Path
			if path == "" {
				path = "/"
			}

			res, err := app.Test(NewTestRequest(t, method, path, tC.Body, tC.Headers), -1)
			require.NoError(t, err, "request error")
			defer res.Body.Close()

			raw, err := io.ReadAll(res.Body)
			require.NoError(t, err, "reading response error")

			if tC.ShowResp {
				t.Logf("\n\n >>> %s %s: %s\n\n", method, path, raw)
			}

			assert.Equal(t, tC.WantStatus, res.StatusCode, "wrong status code: %s", raw)

			var body map[string]any
			require.NoError(t, json.Unmarshal(raw, &body), "response should be json: %s", raw)

			wantRespStatus := StatusOK
			if tC.WantStatus >= http.StatusBadRequest {
				wantRespStatus = StatusErr
			}

			assert.Equal(t, wantRespStatus, body["status"], "wrong response status")

			if tC.Check != nil {
				tC.Check(t, body)
			}
		})
	}
}

// NewTestRequest builds a request for app.Test. When body is not nil it's
// marshalled as JSON and the Content-Type header is set.
func NewTestRequest(t *testing.T, method, path string, body any, headers map[string]string) *http.Request {
	t.Helper()

	var reqBody io.Reader

	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err, "json marshal error")
		reqBody = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reqBody)

	if body != nil {
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return req
}

// RespData returns the "data" field of a JSON response as a map.
func RespData(t *testing.T, body map[string]any) map[string]any {
	t.Helper()

	data, ok := body["data"].(map[string]any)
	require.True(t, ok, "response data should be an object")

	return data
}

func withLocals(locals map[string]any) fiber.Handler {
	return func(c *fiber.Ctx) error {
		for k, v := range locals {
			c.Locals(k, v)
		}
		return c.Next()
	}
}

//* Stripe

// Stripe test tokens. Unlike card numbers with an exp date or saved pm_ IDs,
// they never expire. See https://docs.stripe.com/testing#cards
const (
	StripeTokenVisa       = "tok_visa"
	StripeTokenMastercard = "tok_mastercard"
)

// NewTestPaymentMethod creates a new card payment method (not attached to any
// customer) from a Stripe test token. stripe.Key must be set before calling it
// (payment.NewStripePaymentService sets it).
func NewTestPaymentMethod(t *testing.T, token string) string {
	t.Helper()

	pm, err := paymentmethod.New(&stripe.PaymentMethodParams{
		Type: stripe.String("card"),
		Card: &stripe.PaymentMethodCardParams{
			Token: stripe.String(token),
		},
		BillingDetails: &stripe.PaymentMethodBillingDetailsParams{
			Name: stripe.String("TESTING CARD"),
		},
	})

	require.NoError(t, err, "error creating test payment method")

	return pm.ID
}

// NewSavedTestPaymentMethod creates a payment method already attached to cusID.
func NewSavedTestPaymentMethod(t *testing.T, token, cusID string) string {
	t.Helper()

	pmID := NewTestPaymentMethod(t, token)

	_, err := paymentmethod.Attach(pmID, &stripe.PaymentMethodAttachParams{
		Customer: stripe.String(cusID),
	})

	require.NoError(t, err, "error attaching test payment method")

	return pmID
}
