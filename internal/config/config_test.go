package config

import (
	"encoding/base64"
	"net/netip"
	"strings"
	"testing"
)

func TestLoadDefaultsSelectedDatabaseConnection(t *testing.T) {
	setCoreEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !strings.HasPrefix(cfg.DBConnection, "postgres://") {
		t.Fatalf("DBConnection = %q, want PostgreSQL URL", cfg.DBConnection)
	}
}

func TestLoadValidatesEmailFrom(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("EMAIL_FROM", "not an email address")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "EMAIL_FROM") {
		t.Fatalf("Load() error = %v, want sender validation error", err)
	}
}

func TestLoadRequiresStorageConfigurationWhenIncluded(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("S3_REGION", "")
	t.Setenv("S3_BUCKET", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want storage validation error")
	}
	for _, key := range []string{"S3_REGION", "S3_BUCKET"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("Load() error = %q, want %s", err, key)
		}
	}
}

func TestLoadAllowsLocalStorageWithoutS3(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("STORAGE_DRIVER", "local")
	t.Setenv("STORAGE_LOCAL_DIR", "./uploads")
	t.Setenv("S3_REGION", "")
	t.Setenv("S3_BUCKET", "")

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func TestLoadRejectsPartialStorageCredentials(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("S3_REGION", "auto")
	t.Setenv("S3_BUCKET", "acme-dev")
	t.Setenv("S3_ACCESS_KEY", "access-key")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "S3_SECRET_KEY") {
		t.Fatalf("Load() error = %v, want incomplete storage credentials error", err)
	}
}

func TestLoadRejectsInvalidTypedValues(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("APP_ENV", "staging")
	t.Setenv("LOG_HTTP", "sometimes")
	t.Setenv("SESSION_EXPIRY", "0s")
	t.Setenv("TRUSTED_PROXY_CIDRS", "not-a-cidr")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want typed value validation error")
	}
	for _, value := range []string{"APP_ENV", "LOG_HTTP", "SESSION_EXPIRY", "TRUSTED_PROXY_CIDRS"} {
		if !strings.Contains(err.Error(), value) {
			t.Errorf("Load() error = %q, want %s", err, value)
		}
	}
}

func TestLoadParsesTrustedProxyCIDRsWithLoopbackDefaults(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("TRUSTED_PROXY_CIDRS", "10.0.0.0/8, 172.16.0.0/12")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	for _, address := range []string{"127.0.0.1", "::1", "10.20.30.40", "172.20.0.1"} {
		parsed := netip.MustParseAddr(address)
		var trusted bool
		for _, prefix := range cfg.TrustedProxyCIDRs {
			if prefix.Contains(parsed) {
				trusted = true
				break
			}
		}
		if !trusted {
			t.Errorf("trusted proxy CIDRs do not contain %s: %v", address, cfg.TrustedProxyCIDRs)
		}
	}
}

func TestRenderIncludesOnlyPublicValues(t *testing.T) {
	cfg := &Config{
		AppEnv:            EnvironmentProduction,
		AppURL:            "https://app.example.com",
		SupportEmail:      "support@example.com",
		RobotsNoIndex:     true,
		UmamiWebsiteID:    "website-id",
		UmamiHost:         "analytics.example.com",
		PlausibleDomain:   "app.example.com",
		PlausibleHost:     "plausible.example.com",
		GoogleAnalyticsID: "G-EXAMPLE",
	}

	render := cfg.Render()
	if render.AppEnv != cfg.AppEnv || render.AppURL != cfg.AppURL || render.SupportEmail != cfg.SupportEmail {
		t.Fatalf("Render() core values = %#v", render)
	}
	if !render.RobotsNoIndex || render.UmamiWebsiteID != cfg.UmamiWebsiteID || render.UmamiHost != cfg.UmamiHost {
		t.Fatalf("Render() analytics values = %#v", render)
	}
	if render.PlausibleDomain != cfg.PlausibleDomain || render.PlausibleHost != cfg.PlausibleHost || render.GoogleAnalyticsID != cfg.GoogleAnalyticsID {
		t.Fatalf("Render() analytics values = %#v", render)
	}
	if !render.IsProduction() {
		t.Fatal("Render() lost the production environment")
	}
}

func setCoreEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"APP_ENV",
		"APP_URL",
		"SESSION_EXPIRY",
		"TRUSTED_PROXY_CIDRS",
		"DB_CONNECTION",
		"LOG_LEVEL",
		"LOG_FORMAT",
		"LOG_HTTP",
		"GOOGLE_CLIENT_ID",
		"GOOGLE_CLIENT_SECRET",
		"GITHUB_CLIENT_ID",
		"GITHUB_CLIENT_SECRET",
		"EMAIL_FROM",
		"STORAGE_DRIVER",
		"STORAGE_LOCAL_DIR",
		"S3_REGION",
		"S3_BUCKET",
		"S3_ACCESS_KEY",
		"S3_SECRET_KEY",
		"S3_PRESIGN_EXPIRY_PUBLIC",
		"S3_PRESIGN_EXPIRY_PRIVATE",
		"BOOKING_IDENTITY_KEY",
		"BOOKING_IDENTITY_KEY_ID",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_URL", "http://localhost:8090")
	t.Setenv("EMAIL_FROM", "noreply@example.com")
	t.Setenv("S3_REGION", "auto")
	t.Setenv("S3_BUCKET", "acme-dev")
	t.Setenv("BOOKING_IDENTITY_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("BOOKING_IDENTITY_KEY_ID", "primary")
}

func TestLoadRequiresBookingIdentityKey(t *testing.T) {
	setCoreEnvironment(t)
	t.Setenv("BOOKING_IDENTITY_KEY", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "BOOKING_IDENTITY_KEY") {
		t.Fatalf("Load() error = %v, want BOOKING_IDENTITY_KEY validation error", err)
	}
}

func TestLoadRejectsMalformedBookingIdentityKey(t *testing.T) {
	for name, value := range map[string]string{
		"not base64": "not base64!",
		"short key":  base64.StdEncoding.EncodeToString([]byte("short")),
	} {
		t.Run(name, func(t *testing.T) {
			setCoreEnvironment(t)
			t.Setenv("BOOKING_IDENTITY_KEY", value)

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), "BOOKING_IDENTITY_KEY") {
				t.Fatalf("Load() error = %v, want BOOKING_IDENTITY_KEY validation error", err)
			}
		})
	}
}
