package middleware

import (
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestRateLimiterEnforcesLimitPerIP(t *testing.T) {
	limiter := NewRateLimiter(2, time.Minute)
	t.Cleanup(limiter.Close)
	if !limiter.Allow("192.0.2.1") || !limiter.Allow("192.0.2.1") {
		t.Fatal("RateLimiter rejected a request below the limit")
	}
	if limiter.Allow("192.0.2.1") {
		t.Fatal("RateLimiter accepted a request above the limit")
	}
	if !limiter.Allow("192.0.2.2") {
		t.Fatal("RateLimiter leaked limits across IP addresses")
	}
}

func TestGetClientIPIgnoresForwardedHeadersFromUntrustedClient(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("X-Real-IP", "192.0.2.20")
	request.Header.Set("X-Forwarded-For", "192.0.2.30, 192.0.2.40")

	if got := getClientIPWithTrustedProxies(request, trustedProxyCIDRs("10.0.0.0/8")); got != "192.0.2.10" {
		t.Fatalf("getClientIP() = %q, want 192.0.2.10", got)
	}
}

func TestGetClientIPUsesForwardedAddressFromLoopbackProxy(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "127.0.0.1:1234"
	request.Header.Set("X-Forwarded-For", "198.51.100.99, 192.0.2.30")

	if got := getClientIPWithTrustedProxies(request, trustedProxyCIDRs("127.0.0.0/8")); got != "192.0.2.30" {
		t.Fatalf("getClientIP() = %q, want 192.0.2.30", got)
	}
}

func TestGetClientIPUsesForwardedAddressFromTrustedNetworkProxy(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.20.30.40:1234"
	request.Header.Set("X-Forwarded-For", "198.51.100.99, 192.0.2.30")

	if got := getClientIPWithTrustedProxies(request, trustedProxyCIDRs("10.0.0.0/8")); got != "192.0.2.30" {
		t.Fatalf("getClientIP() = %q, want 192.0.2.30", got)
	}
}

func TestGetClientIPSkipsTrustedAddressesInForwardedChain(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.20.30.40:1234"
	request.Header.Set("X-Forwarded-For", "192.0.2.30, 10.10.0.5")

	if got := getClientIPWithTrustedProxies(request, trustedProxyCIDRs("10.0.0.0/8")); got != "192.0.2.30" {
		t.Fatalf("getClientIP() = %q, want 192.0.2.30", got)
	}
}

func TestClientIPResolverUsesCopiedTrustedProxies(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "10.20.30.40:1234"
	request.Header.Set("X-Forwarded-For", "192.0.2.30")
	trusted := trustedProxyCIDRs("10.0.0.0/8")
	resolver := NewClientIPResolver(trusted)
	trusted[0] = netip.MustParsePrefix("172.16.0.0/12")

	got := resolver.ClientIP(request)
	if got != "192.0.2.30" {
		t.Fatalf("ClientIP() = %q, want 192.0.2.30", got)
	}
}

func trustedProxyCIDRs(values ...string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefixes = append(prefixes, netip.MustParsePrefix(value))
	}
	return prefixes
}
