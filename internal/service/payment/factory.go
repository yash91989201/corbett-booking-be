package payment

import (
	"github.com/yash91989201/corbett-booking-be/internal/config"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

func NewProvider(cfg *config.Config, subscriptions *service.SubscriptionService) (Provider, error) {
	return NewStripeProvider(cfg, subscriptions), nil
}
