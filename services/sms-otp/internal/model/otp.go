package model

// SendOTPRequest représente une demande d'envoi d'un OTP par SMS.
type SendOTPRequest struct {
	// Phone est le numéro au format E.164 (ex: +22670000000).
	Phone string `json:"phone" validate:"required,e164"`
}

// SendOTPResponse représente la réponse après envoi d'un OTP.
type SendOTPResponse struct {
	Message   string `json:"message"`
	ExpiresIn int    `json:"expires_in"`
}

// VerifyOTPRequest représente la demande de vérification d'un OTP.
type VerifyOTPRequest struct {
	// Phone est le numéro au format E.164 (ex: +22670000000).
	Phone string `json:"phone" validate:"required,e164"`
	// Code est le code OTP à 6 chiffres.
	Code string `json:"code" validate:"required,len=6"`
}

// VerifyOTPResponse représente la réponse après vérification d'un OTP.
type VerifyOTPResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
}

// APIResponse enveloppe JSON uniforme pour tous les endpoints.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

