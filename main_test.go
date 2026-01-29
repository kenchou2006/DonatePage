package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"DonatePage/pkg/stripeutils"

	"github.com/joho/godotenv"
)

var (
	envOnce sync.Once
	envErr  error
)

func ensureEnvLoaded(t *testing.T) {
	t.Helper()
	envOnce.Do(func() {
		envErr = godotenv.Load()
		if envErr != nil && os.IsNotExist(envErr) {
			envErr = nil
		}
	})
	if envErr != nil {
		t.Fatalf("failed to load .env: %v", envErr)
	}
}

func TestValidateSecretKey(t *testing.T) {
	ensureEnvLoaded(t)
	envKey := os.Getenv("STRIPE_SECRET_KEY")
	if envKey == "" {
		t.Skip("STRIPE_SECRET_KEY not set; skipping key validation test")
	}

	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{name: "valid_env_key", key: envKey, wantErr: false},
		{name: "empty", key: "", wantErr: true},
		{name: "short", key: "sk_test_short", wantErr: true},
		{name: "bad_prefix", key: "pk_test_12345678901234567890", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := stripeutils.ValidateSecretKey(tc.key)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected nil error but got %v", err)
			}
		})
	}
}

func TestEnsureCurrencySupported(t *testing.T) {
	if err := stripeutils.EnsureCurrencySupported("twd"); err != nil {
		t.Fatalf("expected twd to be supported: %v", err)
	}
	if err := stripeutils.EnsureCurrencySupported("usd"); err == nil {
		t.Fatalf("expected usd to be rejected")
	}
}

func TestEnforceCurrencyMinimum(t *testing.T) {
	if err := stripeutils.EnforceCurrencyMinimum("twd", 20); err != nil {
		t.Fatalf("expected amount >= minimum to pass: %v", err)
	}
	if err := stripeutils.EnforceCurrencyMinimum("twd", 10); err == nil {
		t.Fatalf("expected amount below minimum to fail")
	}
}

func TestBuildBaseURL(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "example.com"
	req.Header.Set("X-Forwarded-Proto", "https")

	base := stripeutils.BuildBaseURLFromRequest(req)
	if base != "https://example.com/" {
		t.Fatalf("unexpected base url: %s", base)
	}
}
