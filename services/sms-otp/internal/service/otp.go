package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"api-otp-sms/services/sms-otp/config"
	"api-otp-sms/services/sms-otp/internal"
	"api-otp-sms/services/sms-otp/internal/model"

	"go.uber.org/zap"
)

// TwilioSender envoie des SMS via l'API Twilio.
// Il implémente l'interface internal.SMSSender.
type TwilioSender struct {
	sid    string
	token  string
	from   string
	client *http.Client
}

// NewTwilioSender construit un TwilioSender prêt à l'emploi.
func NewTwilioSender(sid, token, from string) *TwilioSender {
	return &TwilioSender{
		sid:    sid,
		token:  token,
		from:   from,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Send envoie un SMS via l'API Twilio.
func (t *TwilioSender) Send(to, body string) error {
	headers := url.Values{}

	headers.Set("To", to)
	headers.Set("From", t.from)
	headers.Set("Body", body)

	req, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", t.sid),
		strings.NewReader(headers.Encode()))
	if err != nil {
		return err
	}
	// Twilio requiert l'auth en BasicAuth.
	req.SetBasicAuth(t.sid, t.token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := t.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("twilio réponse inattendue : %s", resp.Status)
	}
	return nil
}

// OTPService gère la génération, le stockage et la vérification des OTP, ainsi que l'envoi via Twilio.
type OTPService struct {
	repo   internal.OTPRepository
	sender internal.SMSSender
	cfg    *config.Config
	logger *zap.Logger
}

// NewOTPService construit une instance d'OTPService.
func NewOTPService(repo internal.OTPRepository, sender internal.SMSSender, cfg *config.Config, logger *zap.Logger) *OTPService {
	return &OTPService{repo: repo, sender: sender, cfg: cfg, logger: logger}
}

func generateCode(length int) string {
	var b strings.Builder
	for i := 0; i < length; i++ {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return ""
		}
		b.WriteString(digit.String())
	}
	// Pad à gauche si besoin
	return fmt.Sprintf("%0*s", length, b.String())
}

// Send génère un OTP et l'envoie par SMS via Twilio.
func (s *OTPService) Send(ctx context.Context, phone string) (*model.SendOTPResponse, error) {
	code := generateCode(s.cfg.OTPLength)
	if code == "" {
		return nil, fmt.Errorf("impossible de générer l'OTP")
	}

	if err := s.repo.StoreOTP(ctx, phone, code, s.cfg.OTPTTLSeconds); err != nil {
		return nil, err
	}

	body := fmt.Sprintf("Votre code DATAKEYS : %s", code)
	if err := s.sender.Send(phone, body); err != nil {
		s.logger.Error("échec envoi OTP", zap.Error(err), zap.String("phone", phone))
		return nil, err
	}

	s.logger.Info("OTP envoyé", zap.String("phone", phone))
	return &model.SendOTPResponse{Message: "OTP envoyé", ExpiresIn: s.cfg.OTPTTLSeconds}, nil
}

// Verify vérifie un OTP fourni et le supprime en cas de succès (usage unique).
func (s *OTPService) Verify(ctx context.Context, phone string, code string) (*model.VerifyOTPResponse, error) {
	stored, err := s.repo.GetOTP(ctx, phone)
	if err != nil {
		return nil, err
	}
	if code == "" || stored == "" {
		return &model.VerifyOTPResponse{Valid: false, Message: "OTP expiré ou inexistant"}, nil
	}
	if stored != code {
		return &model.VerifyOTPResponse{Valid: false, Message: "Code incorrect"}, nil
	}

	if err := s.repo.DeleteOTP(ctx, phone); err != nil {
		return nil, err
	}
	// Log de succès
	s.logger.Info("OTP vérifié", zap.String("phone", phone))
	return &model.VerifyOTPResponse{Valid: true, Message: "Vérification réussie"}, nil
}
