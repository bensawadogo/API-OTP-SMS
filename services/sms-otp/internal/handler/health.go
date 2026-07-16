package handler

import "github.com/gofiber/fiber/v2"

// HealthHandler fournit un point de santé pour le service.
type HealthHandler struct{}

// NewHealthHandler crée un HealthHandler.
func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

// Check répond aux requêtes GET /health.
func (h *HealthHandler) Check(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"service": "sms-otp",
		"version": "1.0.0",
	})
}
