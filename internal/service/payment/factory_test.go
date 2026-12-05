package payment

import (
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

func TestNewProviderBuildsSelectedProvider(t *testing.T) {
	cfg := &config.Config{
		StripeSecretKey:     "stripe-secret",
		StripeWebhookSecret: "webhook-secret",
	}
	provider, err := NewProvider(cfg, nil)
	if err != nil {
		t.Fatalf("NewProvider() error = %v", err)
	}
	if provider.Name() != model.ProviderStripe {
		t.Fatalf("provider name = %q, want %q", provider.Name(), model.ProviderStripe)
	}
}
