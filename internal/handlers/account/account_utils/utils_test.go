package account_utils

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"prutya/go-api-template/internal/config"
)

func TestRefreshTokenCookieProtection(t *testing.T) {
	cfg := &config.Config{
		AuthenticationRefreshTokenCookieName: "refresh_token",
		AuthenticationRefreshTokenCookiePath: "/account/refresh-session",
	}
	rec := httptest.NewRecorder()
	SetRefreshTokenCookie(cfg, rec, "example", time.Now().Add(time.Hour))

	res := rec.Result()
	defer res.Body.Close()
	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Error("refresh cookie must be Secure, HttpOnly and SameSite=Strict")
	}
}
