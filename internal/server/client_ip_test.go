package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"prutya/go-api-template/internal/config"
	"prutya/go-api-template/internal/logger"
	"prutya/go-api-template/internal/services/authentication_service"
)

type clientIPRecorder struct {
	authentication_service.AuthenticationService
	loginIP, resetIP, captchaIP string
}

func (s *clientIPRecorder) Login(_ context.Context, _, _, _, ip string) (*authentication_service.CreateTokensResult, error) {
	s.loginIP = ip
	return &authentication_service.CreateTokensResult{}, nil
}

func (s *clientIPRecorder) ResetPassword(_ context.Context, _, _, _, ip string) (*authentication_service.CreateTokensResult, error) {
	s.resetIP = ip
	return &authentication_service.CreateTokensResult{}, nil
}

func (s *clientIPRecorder) Verify(_ context.Context, _, ip string) (bool, error) {
	s.captchaIP = ip
	return true, nil
}

func TestClientIP(t *testing.T) {
	log, err := logger.New("error", "json", false)
	if err != nil {
		t.Fatal(err)
	}
	proxies := []string{"192.0.2.10/32", "2001:db8:1::/64"}
	for _, tc := range []struct {
		name               string
		trusted            []string
		peer, realIP, want string
	}{
		{"default ignores headers", nil, "192.0.2.10:1234", "203.0.113.1", "192.0.2.10"},
		{"untrusted peer", proxies, "192.0.2.11:1234", "203.0.113.1", "192.0.2.11"},
		{"trusted proxy", proxies, "192.0.2.10:1234", "198.51.100.2", "198.51.100.2"},
		{"IPv6 proxy", proxies, "[2001:db8:1::5]:443", "2001:db8:2::1", "2001:db8:2::1"},
		{"missing X-Real-IP", proxies, "192.0.2.10:1234", "", ""},
		{"invalid X-Real-IP", proxies, "192.0.2.10:1234", "invalid", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{
				TrustedProxies:                       tc.trusted,
				RequestTimeout:                       time.Second,
				AuthenticationRefreshTokenCookieName: "refresh_token",
			}
			recorder := &clientIPRecorder{}
			router := NewRouter(cfg, log, recorder, nil, nil, recorder)
			post := func(path, body string) {
				t.Helper()
				req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
				req.RemoteAddr = tc.peer
				req.Header.Set("True-Client-IP", "203.0.113.3")
				req.Header.Set("X-Forwarded-For", "203.0.113.4")
				if tc.realIP != "" {
					req.Header.Set("X-Real-IP", tc.realIP)
				}
				res := httptest.NewRecorder()
				router.mux.ServeHTTP(res, req)
				if res.Code != http.StatusOK {
					t.Fatalf("%s returned %d: %s", path, res.Code, res.Body)
				}
			}
			post("/account/login", `{"email":"user@example.com","password":"example"}`)
			post("/account/reset-password", `{"token":"example","newPassword":"Sample123!"}`)
			if recorder.loginIP != tc.want || recorder.resetIP != tc.want || recorder.captchaIP != tc.want {
				t.Errorf("login %q, reset %q, CAPTCHA %q, want %q", recorder.loginIP, recorder.resetIP, recorder.captchaIP, tc.want)
			}
		})
	}
}
