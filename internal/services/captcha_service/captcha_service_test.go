package captcha_service

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"prutya/go-api-template/internal/logger"
)

func TestTurnstileVerification(t *testing.T) {
	log, err := logger.New("error", "json", false)
	if err != nil {
		t.Fatal(err)
	}
	ctx := logger.NewContext(t.Context(), log)
	const ip = "192.0.2.1"
	const key = "test+key&value"

	for _, tc := range []struct {
		name    string
		status  int
		body    string
		valid   bool
		wantErr bool
	}{
		{"accepted", http.StatusOK, `{"success":true}`, true, false},
		{"rejected", http.StatusOK, `{"success":false}`, false, false},
		{"redirect", http.StatusTemporaryRedirect, `{"success":true}`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/siteverify" || r.URL.RawQuery != "" {
					t.Error("expected a POST to /siteverify without query parameters")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if r.Header.Get("Content-Type") != "application/json" {
					t.Error("expected a JSON verification request")
				}
				var body map[string]string
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if !maps.Equal(body, map[string]string{"secret": key, "response": "a+b", "remoteip": ip}) {
					t.Error("incorrect Turnstile JSON payload")
				}
				if tc.status == http.StatusTemporaryRedirect {
					w.Header().Set("Location", "/unexpected")
				}
				w.WriteHeader(tc.status)
				if _, err := w.Write([]byte(tc.body)); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()

			service := NewCaptchaService(ctx, true, server.URL, key).(*captchaService)
			service.httpClient.Transport = server.Client().Transport
			valid, err := service.Verify(ctx, "a+b", ip)
			if valid != tc.valid || (err != nil) != tc.wantErr {
				t.Fatalf("valid = %v, error = %v", valid, err)
			}
		})
	}

	t.Run("plain HTTP", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("verification request sent over plain HTTP")
		}))
		defer server.Close()
		service := NewCaptchaService(ctx, true, server.URL, key)
		if valid, err := service.Verify(ctx, "a+b", ip); valid || err == nil {
			t.Fatal("expected verification to reject plain HTTP")
		}
	})
}
