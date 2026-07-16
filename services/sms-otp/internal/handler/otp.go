package handler

import (
	"api-otp-sms/services/sms-otp/internal/model"
	"api-otp-sms/services/sms-otp/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// OTPHandler expose les endpoints OTP HTTP.
type OTPHandler struct {
	svc    *service.OTPService
	logger *zap.Logger
}

// NewOTPHandler crée un OTPHandler.
func NewOTPHandler(svc *service.OTPService, logger *zap.Logger) *OTPHandler {
	return &OTPHandler{svc: svc, logger: logger}
}

func successResponse(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(model.APIResponse{Success: true, Data: data})
}

func errorResponse(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(model.APIResponse{Success: false, Error: message})
}

// Send gère POST /v1/otp/send.
func (h *OTPHandler) Send(c *fiber.Ctx) error {
	var req model.SendOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "Body JSON invalide")
	}
	if err := validator.New().Struct(req); err != nil {
		return errorResponse(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	resp, err := h.svc.Send(c.Context(), req.Phone)
	if err != nil {
		h.logger.Error("Erreur envoi OTP", zap.Error(err), zap.String("phone", req.Phone))
		return errorResponse(c, fiber.StatusInternalServerError, "Erreur envoi OTP")
	}
	return successResponse(c, resp)
}

// Verify gère POST /v1/otp/verify.
func (h *OTPHandler) Verify(c *fiber.Ctx) error {
	var req model.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return errorResponse(c, fiber.StatusBadRequest, "Body JSON invalide")
	}
	if err := validator.New().Struct(req); err != nil {
		return errorResponse(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	resp, err := h.svc.Verify(c.Context(), req.Phone, req.Code)
	if err != nil {
		h.logger.Error("Erreur vérification OTP", zap.Error(err), zap.String("phone", req.Phone))
		return errorResponse(c, fiber.StatusInternalServerError, "Erreur vérification OTP")
	}
	if !resp.Valid {
		return errorResponse(c, fiber.StatusUnauthorized, resp.Message)
	}
	return successResponse(c, resp)
}
