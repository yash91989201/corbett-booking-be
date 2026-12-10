package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentProduction  Environment = "production"
	GoogleOAuthEnabled                 = false
	GitHubOAuthEnabled                 = false
)

type Config struct {
	// Application
	AppEnv        Environment
	AppURL        string
	Port          string
	SupportEmail  string
	RobotsNoIndex bool

	// Database
	DBConnection string

	// Security
	SessionExpiry            time.Duration
	TokenEmailVerifyExpiry   time.Duration
	TokenPasswordResetExpiry time.Duration
	TokenEmailChangeExpiry   time.Duration
	TokenMagicLinkExpiry     time.Duration
	TrustedProxyCIDRs        []netip.Prefix
	BookingIdentityKey       string
	BookingIdentityKeyID     string
	// BookingOTPReuseApproved allows reuse preparation for deployments whose
	// verification provider and automation consumer support it.
	BookingOTPReuseApproved bool
	// BookingDryRunApproved lets automation execute test bookings when its
	// consumer honors the dry-run contract.
	BookingDryRunApproved bool

	// OAuth

	// Email
	EmailFrom string
	// Analytics
	UmamiWebsiteID    string
	UmamiHost         string
	PlausibleDomain   string
	PlausibleHost     string
	GoogleAnalyticsID string

	// Logging
	LogHTTP bool

	// JSON API
	CORSAllowedOrigins []string

	// Storage
	StorageDriver          string
	StorageLocalDir        string
	S3Region               string
	S3Bucket               string
	S3AccessKey            string
	S3SecretKey            string
	S3Endpoint             string
	S3PresignExpiryPublic  time.Duration
	S3PresignExpiryPrivate time.Duration
}

type RenderConfig struct {
	AppEnv            Environment
	AppURL            string
	SupportEmail      string
	RobotsNoIndex     bool
	UmamiWebsiteID    string
	UmamiHost         string
	PlausibleDomain   string
	PlausibleHost     string
	GoogleAnalyticsID string
}

func Load() (*Config, error) {
	r := envReader{}
	appEnv := Environment(r.string("APP_ENV", ""))
	s3PresignExpiryPublic := 168 * time.Hour
	s3PresignExpiryPrivate := time.Hour
	s3PresignExpiryPublic = r.duration("S3_PRESIGN_EXPIRY_PUBLIC", s3PresignExpiryPublic)
	s3PresignExpiryPrivate = r.duration("S3_PRESIGN_EXPIRY_PRIVATE", s3PresignExpiryPrivate)

	cfg := &Config{
		AppEnv:        appEnv,
		AppURL:        r.string("APP_URL", ""),
		Port:          r.string("PORT", "8090"),
		SupportEmail:  r.string("SUPPORT_EMAIL", "hello@example.com"),
		RobotsNoIndex: r.boolean("ROBOTS_NOINDEX", false),
		DBConnection:  r.string("DB_CONNECTION", "postgres://goilerplate:dev_password@localhost:5432/goilerplate_dev?sslmode=disable"),

		SessionExpiry:            r.duration("SESSION_EXPIRY", 168*time.Hour),
		TokenEmailVerifyExpiry:   r.duration("TOKEN_EMAIL_VERIFY_EXPIRY", 24*time.Hour),
		TokenPasswordResetExpiry: r.duration("TOKEN_PASSWORD_RESET_EXPIRY", time.Hour),
		TokenEmailChangeExpiry:   r.duration("TOKEN_EMAIL_CHANGE_EXPIRY", 24*time.Hour),
		TokenMagicLinkExpiry:     r.duration("TOKEN_MAGIC_LINK_EXPIRY", 10*time.Minute),
		TrustedProxyCIDRs: r.prefixes("TRUSTED_PROXY_CIDRS", []netip.Prefix{
			netip.MustParsePrefix("127.0.0.0/8"),
			netip.MustParsePrefix("::1/128"),
		}),
		BookingIdentityKey:      r.string("BOOKING_IDENTITY_KEY", ""),
		BookingIdentityKeyID:    r.string("BOOKING_IDENTITY_KEY_ID", "primary"),
		BookingOTPReuseApproved: r.boolean("BOOKING_OTP_REUSE_APPROVED", false),
		BookingDryRunApproved:   r.boolean("BOOKING_DRY_RUN_APPROVED", false),

		EmailFrom:         r.string("EMAIL_FROM", "noreply@example.com"),
		UmamiWebsiteID:    r.string("UMAMI_WEBSITE_ID", ""),
		UmamiHost:         r.string("UMAMI_HOST", "cloud.umami.is"),
		PlausibleDomain:   r.string("PLAUSIBLE_DOMAIN", ""),
		PlausibleHost:     r.string("PLAUSIBLE_HOST", "plausible.io"),
		GoogleAnalyticsID: r.string("GOOGLE_ANALYTICS_ID", ""),

		LogHTTP: r.boolean("LOG_HTTP", true),

		CORSAllowedOrigins:     r.origins("CORS_ALLOWED_ORIGINS"),
		StorageDriver:          r.string("STORAGE_DRIVER", "s3"),
		StorageLocalDir:        r.string("STORAGE_LOCAL_DIR", "./uploads"),
		S3Region:               r.string("S3_REGION", ""),
		S3Bucket:               r.string("S3_BUCKET", ""),
		S3AccessKey:            r.string("S3_ACCESS_KEY", ""),
		S3SecretKey:            r.string("S3_SECRET_KEY", ""),
		S3Endpoint:             r.string("S3_ENDPOINT", ""),
		S3PresignExpiryPublic:  s3PresignExpiryPublic,
		S3PresignExpiryPrivate: s3PresignExpiryPrivate,
	}

	validationErrors := append(r.errors, cfg.validate()...)
	if len(validationErrors) > 0 {
		return nil, fmt.Errorf("invalid configuration: %w", errors.Join(validationErrors...))
	}

	return cfg, nil
}

func (c *Config) validate() []error {
	var errs []error

	if c.AppEnv != EnvironmentDevelopment && c.AppEnv != EnvironmentProduction {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q", EnvironmentDevelopment, EnvironmentProduction))
	}
	if err := validateAppURL(c.AppURL); err != nil {
		errs = append(errs, err)
	}
	if err := validatePort(c.Port); err != nil {
		errs = append(errs, err)
	}
	if c.DBConnection == "" {
		errs = append(errs, errors.New("DB_CONNECTION is required"))
	}
	if c.SessionExpiry <= 0 {
		errs = append(errs, errors.New("SESSION_EXPIRY must be greater than zero"))
	}
	if err := validateBookingIdentityKey(c.BookingIdentityKey); err != nil {
		errs = append(errs, err)
	}
	if c.BookingIdentityKeyID == "" {
		errs = append(errs, errors.New("BOOKING_IDENTITY_KEY_ID is required"))
	}

	if c.EmailFrom == "" {
		errs = append(errs, errors.New("EMAIL_FROM is required"))
	} else if _, err := mail.ParseAddress(c.EmailFrom); err != nil {
		errs = append(errs, errors.New("EMAIL_FROM must be a valid email address"))
	}
	switch c.StorageDriver {
	case "local":
		if c.StorageLocalDir == "" {
			errs = append(errs, errors.New("STORAGE_LOCAL_DIR is required when STORAGE_DRIVER is local"))
		}
	case "s3":
		required := []struct {
			key   string
			value string
		}{
			{key: "S3_REGION", value: c.S3Region},
			{key: "S3_BUCKET", value: c.S3Bucket},
		}
		for _, field := range required {
			if field.value == "" {
				errs = append(errs, fmt.Errorf("%s is required when STORAGE_DRIVER is s3", field.key))
			}
		}
		if (c.S3AccessKey == "") != (c.S3SecretKey == "") {
			errs = append(errs, errors.New("storage credentials require both S3_ACCESS_KEY and S3_SECRET_KEY"))
		}
	default:
		errs = append(errs, errors.New("STORAGE_DRIVER must be \"local\" or \"s3\""))
	}

	return errs
}

func validateBookingIdentityKey(value string) error {
	if value == "" {
		return errors.New("BOOKING_IDENTITY_KEY is required")
	}
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return errors.New("BOOKING_IDENTITY_KEY must be base64-encoded")
	}
	if len(key) != 32 {
		return errors.New("BOOKING_IDENTITY_KEY must decode to 32 bytes")
	}
	return nil
}

func validateAppURL(value string) error {
	if value == "" {
		return errors.New("APP_URL is required")
	}
	return validateAbsoluteHTTPURL("APP_URL", value)
}

func validateAbsoluteHTTPURL(key, value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%s must be an absolute HTTP or HTTPS URL", key)
	}
	return nil
}

func validatePort(value string) error {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("PORT must be a number between 1 and 65535")
	}
	return nil
}

type envReader struct {
	errors []error
}

func (r *envReader) string(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func (r *envReader) boolean(key string, fallback bool) bool {
	value := r.string(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		r.errors = append(r.errors, fmt.Errorf("%s must be a boolean: %w", key, err))
		return fallback
	}
	return parsed
}

func (r *envReader) duration(key string, fallback time.Duration) time.Duration {
	value := r.string(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		r.errors = append(r.errors, fmt.Errorf("%s must be a Go duration: %w", key, err))
		return fallback
	}
	return parsed
}

func (r *envReader) integer(key string, fallback int) int {
	value := r.string(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		r.errors = append(r.errors, fmt.Errorf("%s must be an integer: %w", key, err))
		return fallback
	}
	return parsed
}

func (r *envReader) prefixes(key string, fallback []netip.Prefix) []netip.Prefix {
	prefixes := append([]netip.Prefix(nil), fallback...)
	value := r.string(key, "")
	if value == "" {
		return prefixes
	}

	for _, candidate := range strings.Split(value, ",") {
		candidate = strings.TrimSpace(candidate)
		prefix, err := netip.ParsePrefix(candidate)
		if err != nil {
			r.errors = append(r.errors, fmt.Errorf("%s must contain comma-separated IP CIDRs: %q", key, candidate))
			continue
		}
		prefixes = append(prefixes, prefix.Masked())
	}

	return prefixes
}

func (c *Config) IsDevelopment() bool {
	return c.AppEnv == EnvironmentDevelopment
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == EnvironmentProduction
}

func (c *Config) Render() RenderConfig {
	return RenderConfig{
		AppEnv:            c.AppEnv,
		AppURL:            c.AppURL,
		SupportEmail:      c.SupportEmail,
		RobotsNoIndex:     c.RobotsNoIndex,
		UmamiWebsiteID:    c.UmamiWebsiteID,
		UmamiHost:         c.UmamiHost,
		PlausibleDomain:   c.PlausibleDomain,
		PlausibleHost:     c.PlausibleHost,
		GoogleAnalyticsID: c.GoogleAnalyticsID,
	}
}

func (c RenderConfig) IsProduction() bool {
	return c.AppEnv == EnvironmentProduction
}
