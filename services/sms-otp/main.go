package main

import (
	"log"
	"os"

	"api-otp-sms/services/sms-otp/config"
	"api-otp-sms/services/sms-otp/internal/handler"
	"api-otp-sms/services/sms-otp/internal/model"
	"api-otp-sms/services/sms-otp/internal/repository"
	"api-otp-sms/services/sms-otp/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"
)

func main() {
	// 1. Config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erreur chargement config : %v", err)
	}

	// 2. Logger zap
	appEnv := os.Getenv("APP_ENV")
	var loggerZap *zap.Logger
	if appEnv == "development" {
		loggerZap, err = zap.NewDevelopment()
	} else {
		loggerZap, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("Erreur init logger : %v", err)
	}
	defer loggerZap.Sync()

	loggerZap.Info("Démarrage sms-otp",
		zap.String("port", cfg.AppPort),
		zap.String("env", appEnv),
	)

	// 3. Redis
	repo, err := repository.NewRedisRepository(cfg.RedisURL)
	if err != nil {
		loggerZap.Fatal("Redis connexion échouée", zap.Error(err))
	}

	// 4. TwilioSender
	twilioSender := service.NewTwilioSender(cfg.TwilioSID, cfg.TwilioToken, cfg.TwilioFrom)

	// 5. OTPService
	otpService := service.NewOTPService(repo, twilioSender, cfg, loggerZap)

	// 6. Handlers

	otpHandler := handler.NewOTPHandler(otpService, loggerZap)
	healthHandler := handler.NewHealthHandler()

	// 7. Fiber app + ErrorHandler JSON
	app := fiber.New(fiber.Config{
		AppName: "DATAKEYS SMS-OTP API",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(model.APIResponse{Success: false, Error: err.Error()})
		},
	})

	// 8. Middlewares (ordre strict)
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{AllowOrigins: "*", AllowMethods: "GET,POST,OPTIONS"}))

	// 9. Routes
	app.Get("/health", healthHandler.Check)

	v1 := app.Group("/v1")
	otp := v1.Group("/otp")
	otp.Post("/send", otpHandler.Send)
	otp.Post("/verify", otpHandler.Verify)

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(404).JSON(model.APIResponse{Success: false, Error: "Route non trouvée"})
	})

	// 10. Démarrage serveur
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		loggerZap.Fatal("Serveur arrêté", zap.Error(err))
	}
}
