package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"api-otp-sms/services/sms-otp/config"
	"api-otp-sms/services/sms-otp/internal"
	"api-otp-sms/services/sms-otp/internal/handler"
	"api-otp-sms/services/sms-otp/internal/model"
	"api-otp-sms/services/sms-otp/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type MockOTPRepository struct{ mock.Mock }

func (m *MockOTPRepository) StoreOTP(ctx context.Context, phone string, code string, ttl int) error {
	return m.Called(ctx, phone, code, ttl).Error(0)
}
func (m *MockOTPRepository) GetOTP(ctx context.Context, phone string) (string, error) {
	args := m.Called(ctx, phone)
	return args.String(0), args.Error(1)
}
func (m *MockOTPRepository) DeleteOTP(ctx context.Context, phone string) error {
	return m.Called(ctx, phone).Error(0)
}

type MockSMSSender struct{ mock.Mock }

func (m *MockSMSSender) Send(to, body string) error {
	return m.Called(to, body).Error(0)
}

func setupHandler(t *testing.T, repo *MockOTPRepository, sender *MockSMSSender) *fiber.App {
	t.Helper()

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

	var r internal.OTPRepository = repo
	var s internal.SMSSender = sender

	svc := service.NewOTPService(r, s, cfg, logger)

	app := fiber.New()
	h := handler.NewOTPHandler(svc, logger)
	app.Post("/v1/otp/send", h.Send)
	app.Post("/v1/otp/verify", h.Verify)
	return app
}

func doRequest(app *fiber.App, method, path string, body []byte) (*httptest.ResponseRecorder, error) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := app.Test(req)
	if err != nil {
		return nil, err
	}

	rec := httptest.NewRecorder()
	rec.Code = httpResp.StatusCode
	b, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}
	rec.Body.Write(b)
	return rec, nil
}

func TestSend_ValidRequest(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	phone := "+22670000000"

	repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), 300).
		Return(nil).
		Once()
	sender.On("Send", phone, mock.AnythingOfType("string")).Return(nil).Once()

	payload := map[string]any{"phone": phone}
	b, _ := json.Marshal(payload)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/send", b)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.Code)

	httpRaw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var out model.APIResponse
	require.NoError(t, json.Unmarshal(httpRaw, &out))
	require.True(t, out.Success)
	require.NotNil(t, out.Data)
}

func TestSend_InvalidPhone(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	payload := map[string]any{"phone": "0022670000000"}
	b, _ := json.Marshal(payload)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/send", b)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.Code)

	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "StoreOTP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSend_EmptyBody(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/send", []byte{})
	require.NoError(t, err)
	require.Equal(t, fiber.StatusBadRequest, resp.Code)

	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "StoreOTP", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSend_ServiceError(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	phone := "+22670000000"

	repo.On("StoreOTP", mock.Anything, phone, mock.AnythingOfType("string"), 300).
		Return(errors.New("redis down")).
		Once()

	payload := map[string]any{"phone": phone}
	b, _ := json.Marshal(payload)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/send", b)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusInternalServerError, resp.Code)

	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestVerify_ValidCode(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	phone := "+22670000000"
	code := "123456"

	repo.On("GetOTP", mock.Anything, phone).Return(code, nil).Once()
	repo.On("DeleteOTP", mock.Anything, phone).Return(nil).Once()

	payload := map[string]any{"phone": phone, "code": code}
	b, _ := json.Marshal(payload)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/verify", b)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.Code)

	httpRaw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var out model.APIResponse
	require.NoError(t, json.Unmarshal(httpRaw, &out))
	require.True(t, out.Success)
}

func TestVerify_WrongCode(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	phone := "+22670000000"
	code := "000000"

	repo.On("GetOTP", mock.Anything, phone).Return("123456", nil).Once()

	payload := map[string]any{"phone": phone, "code": code}
	b, _ := json.Marshal(payload)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/verify", b)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusUnauthorized, resp.Code)

	repo.AssertNotCalled(t, "DeleteOTP", mock.Anything, mock.Anything)
	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
}

func TestVerify_MalformedJSON(t *testing.T) {
	repo := new(MockOTPRepository)
	sender := new(MockSMSSender)
	app := setupHandler(t, repo, sender)

	resp, err := doRequest(app, fiber.MethodPost, "/v1/otp/verify", []byte(`not json {`))
	require.NoError(t, err)
	require.Equal(t, fiber.StatusBadRequest, resp.Code)

	repo.AssertNotCalled(t, "GetOTP", mock.Anything, mock.Anything)
	sender.AssertNotCalled(t, "Send", mock.Anything, mock.Anything)
}
