package account

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prutya/go-api-template/internal/handlers/utils"
	"prutya/go-api-template/internal/logger"
	"prutya/go-api-template/internal/services/authentication_service"
)

type verificationServiceStub struct {
	authentication_service.AuthenticationService
	err error
}

func (s verificationServiceStub) VerifyEmail(context.Context, string, string) error {
	return s.err
}

func TestVerifyEmailDoesNotIssueCredentials(t *testing.T) {
	log, err := logger.New("error", "json", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, testCase := range []struct {
		name   string
		err    error
		status int
	}{
		{"success", nil, http.StatusNoContent},
		{"invalid OTP", authentication_service.ErrInvalidOTP, http.StatusUnprocessableEntity},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/account/verify-email", strings.NewReader(`{"email":"user@example.com","otp":"123456"}`))
			rec := httptest.NewRecorder()
			handler := utils.NewLoggerMiddleware(log)(NewVerifyEmailHandler(verificationServiceStub{err: testCase.err}))
			handler.ServeHTTP(rec, req)
			if rec.Code != testCase.status {
				t.Fatalf("status = %d, want %d", rec.Code, testCase.status)
			}
			if len(rec.Header().Values("Set-Cookie")) != 0 || strings.Contains(rec.Body.String(), "accessToken") {
				t.Fatal("verification issued authentication credentials")
			}
			if testCase.err == nil && rec.Body.Len() != 0 {
				t.Fatal("successful verification should have an empty response")
			}
		})
	}
}
