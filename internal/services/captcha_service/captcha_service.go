package captcha_service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"prutya/go-api-template/internal/logger"
)

type CaptchaService interface {
	Verify(ctx context.Context, captchaResponse string, ip string) (bool, error)
}

type captchaService struct {
	httpClient *http.Client
	baseURL    string
	secretKey  string
}

func NewCaptchaService(
	ctx context.Context,
	enabled bool,
	baseURL string,
	secretKey string,
) CaptchaService {
	if !enabled {
		return newNoopCaptchaService(ctx)
	}

	// TODO: Make configurable
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = 100
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 100
	transport.IdleConnTimeout = 90 * time.Second
	transport.TLSHandshakeTimeout = 10 * time.Second

	// TODO: Make configurable
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			// A 307 or 308 could forward the secret to another endpoint.
			return http.ErrUseLastResponse
		},
	}

	return &captchaService{
		httpClient: httpClient,
		baseURL:    baseURL,
		secretKey:  secretKey,
	}
}

type turnstileRequest struct {
	Secret   string `json:"secret"`
	Response string `json:"response"`
	RemoteIP string `json:"remoteip"`
}

// NOTE: The actual response from the Turnstile API has more fields
type turnstilePartialResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes,omitempty"`
}

func (s *captchaService) Verify(ctx context.Context, captchaResponse string, ip string) (bool, error) {
	logger := logger.MustFromContext(ctx)

	requestBody := turnstileRequest{
		Secret:   s.secretKey,
		Response: captchaResponse,
		RemoteIP: ip,
	}

	// #nosec G117 -- Turnstile requires the secret in the HTTPS verification request body.
	jsonRequestBody, err := json.Marshal(requestBody)
	if err != nil {
		return false, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/siteverify", bytes.NewReader(jsonRequestBody))
	if err != nil {
		return false, err
	}
	if req.URL.Scheme != "https" {
		return false, errors.New("captcha verification requires HTTPS")
	}
	req.Header.Set("Content-Type", "application/json")

	logger.DebugContext(ctx, "sending captcha verification request")

	startTime := time.Now()

	response, err := s.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()

	requestDuration := time.Since(startTime)

	logger.DebugContext(ctx, "captcha verification response", "status_code", response.StatusCode, "duration", requestDuration)

	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected Turnstile verification status code %d", response.StatusCode)
	}

	responseBody := &turnstilePartialResponse{}
	if err := json.NewDecoder(response.Body).Decode(responseBody); err != nil {
		return false, err
	}

	if !responseBody.Success {
		logger.WarnContext(ctx, "captcha verification failed", "error_codes", responseBody.ErrorCodes)

		return false, nil
	}

	logger.DebugContext(ctx, "captcha verification succeeded")

	return true, nil
}
