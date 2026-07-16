package handler_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"api-otp-sms/services/sms-otp/internal/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func setupHealthApp() *fiber.App {
	app := fiber.New()
	h := handler.NewHealthHandler()
	app.Get("/health", h.Check)
	return app
}

func TestHealthCheck_Status(t *testing.T) {
	// GET /health
	app := setupHealthApp()

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHealthCheck_Body(t *testing.T) {
	// GET /health - JSON payload
	app := setupHealthApp()

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	var body map[string]any
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &body))

	require.Equal(t, "ok", body["status"])
	require.Equal(t, "sms-otp", body["service"])
}
