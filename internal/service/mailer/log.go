package mailer

import (
	"context"
	"log/slog"
)

// LogMailer writes email messages to the server log. It needs no external
// service, and auth links stay usable in development because the text body
// contains them.
//
// shortcut: messages are never delivered, wire a real transport before
// production.
type LogMailer struct {
	fromEmail string
}

func NewLogMailer(fromEmail string) *LogMailer {
	return &LogMailer{fromEmail: fromEmail}
}

func (m *LogMailer) Name() string {
	return "log"
}

func (m *LogMailer) Send(ctx context.Context, message Message) error {
	slog.InfoContext(ctx, "email delivery disabled; message logged",
		"from", m.fromEmail,
		"to", message.To,
		"subject", message.Subject,
		"text", message.Text,
	)
	return nil
}
