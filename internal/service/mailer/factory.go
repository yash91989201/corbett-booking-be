package mailer

import "github.com/yash91989201/corbett-booking-be/internal/config"

func NewProvider(cfg *config.Config) (Mailer, error) {
	return NewLogMailer(cfg.EmailFrom), nil
}
