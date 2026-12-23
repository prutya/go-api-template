package config

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestLoadTrustedProxies(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Cleanup(viper.Reset)
	if err := os.Mkdir("config", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("config/email-blocklist.conf", nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_TRUSTED_PROXIES", "")
	check := func(want ...string) {
		t.Helper()
		viper.Reset()
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.TrustedProxies, want) {
			t.Fatalf("trusted proxies = %v, want %v", cfg.TrustedProxies, want)
		}
	}
	check()
	if err := os.WriteFile("app.json", []byte(`{"trusted_proxies":["192.0.2.10","::1"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	check("192.0.2.10/32", "::1/128")
	t.Setenv("APP_TRUSTED_PROXIES", "192.0.2.0/24, 2001:db8:1::/64")
	check("192.0.2.0/24", "2001:db8:1::/64")
	t.Setenv("APP_TRUSTED_PROXIES", "192.0.2.10,bad-prefix")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "trusted_proxies[1]") {
		t.Fatalf("expected invalid trusted proxy error, got %v", err)
	}
}
