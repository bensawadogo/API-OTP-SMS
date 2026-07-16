package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config représente la configuration chargée depuis les variables d'environnement.
// Elle est utilisée par toute l'application.
//
// Les variables obligatoires doivent être fournies via l'environnement.
type Config struct {
	AppPort       string
	RedisURL      string
	TwilioSID     string
	TwilioToken   string
	TwilioFrom    string
	OTPLength     int
	OTPTTLSeconds int
	JWTSecret     string
}

// Load charge le fichier .env (si présent) puis lit les variables d'environnement,
// applique les valeurs par défaut et valide les champs obligatoires.
func Load() (*Config, error) {
	_ = godotenv.Load()

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "3001"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	twilioSID := os.Getenv("TWILIO_ACCOUNT_SID")
	if twilioSID == "" {
		return nil, fmt.Errorf("variable TWILIO_ACCOUNT_SID manquante")
	}
	twilioToken := os.Getenv("TWILIO_AUTH_TOKEN")
	if twilioToken == "" {
		return nil, fmt.Errorf("variable TWILIO_AUTH_TOKEN manquante")
	}
	twilioFrom := os.Getenv("TWILIO_FROM")
	if twilioFrom == "" {
		return nil, fmt.Errorf("variable TWILIO_FROM manquante")
	}

	otpLengthStr := os.Getenv("OTP_LENGTH")
	otpLength := 6
	if otpLengthStr != "" {
		if v, err := strconv.Atoi(otpLengthStr); err == nil {
			otpLength = v
		}
	}

	otpTTLStr := os.Getenv("OTP_TTL_SECONDS")
	otpTTL := 300
	if otpTTLStr != "" {
		if v, err := strconv.Atoi(otpTTLStr); err == nil {
			otpTTL = v
		}
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("variable JWT_SECRET manquante")
	}

	return &Config{
		AppPort:        appPort,
		RedisURL:       redisURL,
		TwilioSID:      twilioSID,
		TwilioToken:    twilioToken,
		TwilioFrom:     twilioFrom,
		OTPLength:      otpLength,
		OTPTTLSeconds:  otpTTL,
		JWTSecret:      jwtSecret,
	}, nil
}

