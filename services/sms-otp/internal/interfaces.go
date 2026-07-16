package internal

import (
	"context"

	"api-otp-sms/services/sms-otp/internal/model"
)

// OTPRepository abstrait les opérations de stockage OTP (Redis) pour les tests.
type OTPRepository interface {
	StoreOTP(ctx context.Context, phone string, code string, ttl int) error
	GetOTP(ctx context.Context, phone string) (string, error)
	DeleteOTP(ctx context.Context, phone string) error
}

// SMSSender abstrait l'envoi de SMS (Twilio) pour les tests.
type SMSSender interface {
	Send(to string, body string) error
}

// OTPServiceInterface abstrait le service OTP pour les tests des handlers.
type OTPServiceInterface interface {
	Send(ctx context.Context, phone string) (*model.SendOTPResponse, error)
	Verify(ctx context.Context, phone string, code string) (*model.VerifyOTPResponse, error)
}
