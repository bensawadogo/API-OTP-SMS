package service_test

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"api-otp-sms/services/sms-otp/config"
	"api-otp-sms/services/sms-otp/internal"
	"api-otp-sms/services/sms-otp/internal/service"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type MockOTPRepository struct {
	mock.Mock
}

func (m *MockOTPRepository) StoreOTP(ctx context.Context, phone string, code string, ttl int) error {
	args := m.Called(ctx, phone, code, ttl)
	return args.Error(0)
}

func (m *MockOTPRepository) GetOTP(ctx context.Context, phone string) (string, error) {
	args := m.Called(ctx, phone)
	return args.String(0), args.Error(1)
}

func (m *MockOTPRepository) DeleteOTP(ctx context.Context, phone string) error {
	args := m.Called(ctx, phone)
	return args.Error(0)
}

type MockSMSSender struct {
	mock.Mock
}

func (m *MockSMSSender) Send(to, body string) error {
	args := m.Called(to, body)
	return args.Error(0)
}

func newTestService(repo *MockOTPRepository, sender *MockSMSSender) (*service.OTPService, *config.Config, *zap.Logger) {
	logger, _ := zap.NewDevelopment()
	cfg := &config.Config{
		AppPort:       "3001",
		RedisURL:      "redis://localhost:6379",
		TwilioSID:     "ACxxx",
		TwilioToken:   "token",
		TwilioFrom:    "+10000000000",
		OTPLength:     6,
		OTPTTLSeconds: 300,
		JWTSecret:     "secret",
	}

	// service.OTPService attend des interfaces internal.OTPRepository/SMSSender
	var r internal.OTPRepository = repo
	var s internal.SMSSender = sender

	svc := service.NewOTPService(r, s, cfg, logger)
	return svc, cfg, logger
}

func TestSend_Success(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, cfg, _ := newTestService(repo, sender)

	phone := "+22670000000"
	var generatedCode string

	repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), cfg.OTPTTLSeconds).
		Run(func(args mock.Arguments) { generatedCode = args.Get(2).(string) }).
		Return(nil).Once()

	sender.On("Send", phone, mock.AnythingOfType("string")).Return(nil).Once()

	resp, err := svc.Send(ctx, phone)
	require.NoError(t, err)
	require.NotEmpty(t, resp.Message)
	require.Equal(t, cfg.OTPTTLSeconds, resp.ExpiresIn)

	require.Len(t, generatedCode, cfg.OTPLength)
	require.Regexp(t, regexp.MustCompile(`^\d+$`), generatedCode)

	repo.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestSend_RedisError(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, cfg, _ := newTestService(repo, sender)

	phone := "+22670000000"
	repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), cfg.OTPTTLSeconds).
		Return(errors.New("redis down")).Once()

	// Sender must not be called
	resp, err := svc.Send(ctx, phone)
	require.Error(t, err)
	require.Nil(t, resp)

	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestSend_TwilioError(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, cfg, _ := newTestService(repo, sender)

	phone := "+22670000000"
	repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), cfg.OTPTTLSeconds).
		Return(nil).Once()

	sender.On("Send", phone, mock.AnythingOfType("string")).
		Return(errors.New("twilio unreachable")).Once()

	resp, err := svc.Send(ctx, phone)
	require.Error(t, err)
	require.Nil(t, resp)

	repo.AssertExpectations(t)
	sender.AssertExpectations(t)
}

func TestVerify_Success(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, _, _ := newTestService(repo, sender)

	phone := "+22670000000"
	repo.On("GetOTP", mock.Anything, phone).Return("123456", nil).Once()
	repo.On("DeleteOTP", mock.Anything, phone).Return(nil).Once()

	resp, err := svc.Verify(ctx, phone, "123456")
	require.NoError(t, err)
	require.True(t, resp.Valid)
	require.Equal(t, "Vérification réussie", resp.Message)

	repo.AssertExpectations(t)
}

func TestVerify_WrongCode(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, _, _ := newTestService(repo, sender)

	phone := "+22670000000"
	repo.On("GetOTP", mock.Anything, phone).Return("123456", nil).Once()
	// DeleteOTP must NOT be called

	resp, err := svc.Verify(ctx, phone, "000000")
	require.NoError(t, err)
	require.False(t, resp.Valid)
	require.Contains(t, resp.Message, "Code incorrect")

	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "DeleteOTP", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestVerify_Expired(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)

	svc, _, _ := newTestService(repo, sender)

	phone := "+22670000000"
	repo.On("GetOTP", mock.Anything, phone).Return("", nil).Once()

	resp, err := svc.Verify(ctx, phone, "123456")
	require.NoError(t, err)
	require.False(t, resp.Valid)
	require.Contains(t, resp.Message, "OTP expiré")

	repo.AssertNotCalled(t, "DeleteOTP", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

// TestGenerateCode_Length : 10 exécutions, capture du code injecté dans StoreOTP
func TestGenerateCode_Length(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	svc, cfg, _ := newTestService(repo, sender)

	phone := "+22670000000"

	// allow 10 iterations
	for i := 0; i < 10; i++ {
		var generated string
		repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), cfg.OTPTTLSeconds).
			Run(func(args mock.Arguments) { generated = args.Get(2).(string) }).
			Return(nil).Once()

		sender.On("Send", phone, mock.AnythingOfType("string")).Return(nil).Once()

		resp, err := svc.Send(ctx, phone)
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Note: generated is set in Run closure. It will be non-empty here.
		require.Len(t, generated, cfg.OTPLength)
		require.Regexp(t, regexp.MustCompile(`^\d+$`), generated)
	}

	repo.AssertExpectations(t)
	sender.AssertExpectations(t)
}
