package stripeutils

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
)

const (
	DefaultCurrency    = "twd"
	serverFallbackHost = "localhost:8080"
	edgeFallbackHost   = "localhost:8888"
)

var (
	allowedCurrencies = map[string]struct{}{
		"twd": {},
		"hkd": {},
	}
	currencyMinimums = map[string]int{
		"twd": 20,
		"hkd": 5,
	}
)

func GetStripeKeys() (string, string) {
	pk := strings.TrimSpace(os.Getenv("STRIPE_PUBLISHABLE_KEY"))
	sk := strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	return pk, sk
}

func GetPublishableKey() (string, error) {
	pk, _ := GetStripeKeys()
	if pk == "" || (!strings.HasPrefix(pk, "pk_test_") && !strings.HasPrefix(pk, "pk_live_")) {
		return "", errors.New("Stripe publishable key not configured or invalid.")
	}
	return pk, nil
}

func ValidateSecretKey(sk string) error {
	if sk == "" || len(sk) < 20 {
		return errors.New("Stripe secret key not configured or invalid. Set STRIPE_SECRET_KEY to a valid key (sk_test_... or sk_live_...).")
	}
	if !strings.HasPrefix(sk, "sk_test_") && !strings.HasPrefix(sk, "sk_live_") {
		return errors.New("Stripe secret key not configured or invalid. Set STRIPE_SECRET_KEY to a valid key (sk_test_... or sk_live_...).")
	}
	return nil
}

func NormalizeCurrency(curr string) string {
	return strings.ToLower(strings.TrimSpace(curr))
}

func EnsureCurrencySupported(curr string) error {
	if _, ok := allowedCurrencies[curr]; ok {
		return nil
	}
	return fmt.Errorf("Currency not supported. Supported currencies: %s", SupportedCurrenciesCSV())
}

func SupportedCurrenciesCSV() string {
	keys := make([]string, 0, len(allowedCurrencies))
	for k := range allowedCurrencies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func EnforceCurrencyMinimum(curr string, amount int) error {
	min, ok := currencyMinimums[curr]
	if !ok {
		min = 1
	}
	if amount < min {
		return fmt.Errorf("Donation too small. Minimum is %d %s.", min, strings.ToUpper(curr))
	}
	return nil
}

func BuildBaseURLFromRequest(r *http.Request) string {
	scheme := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if scheme == "" {
		if r.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}

	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = strings.TrimSpace(r.Host)
	}
	if host == "" {
		host = serverFallbackHost
	}

	return buildBaseURL(scheme, host)
}

func BuildBaseURLFromHeaders(proto, host string) string {
	scheme := strings.TrimSpace(proto)
	if scheme == "" {
		scheme = "https"
	}
	h := strings.TrimSpace(host)
	if h == "" {
		h = edgeFallbackHost
	}
	return buildBaseURL(scheme, h)
}

func buildBaseURL(scheme, host string) string {
	base := fmt.Sprintf("%s://%s", scheme, strings.TrimSuffix(host, "/"))
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base
}
