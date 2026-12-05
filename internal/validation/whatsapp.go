package validation

import (
	"errors"
	"strings"
	"unicode"
)

var ErrInvalidWhatsApp = errors.New("whatsapp number must include the country code")

// NormalizeWhatsApp accepts an international number with or without a leading
// plus, spaces, dashes or parentheses, and stores it as "+" followed by 8 to
// 15 digits.
func NormalizeWhatsApp(value string) (string, error) {
	var digits strings.Builder
	for _, r := range value {
		switch {
		case unicode.IsDigit(r):
			digits.WriteRune(r)
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
		default:
			return "", ErrInvalidWhatsApp
		}
	}
	number := digits.String()
	if len(number) < 8 || len(number) > 15 || strings.HasPrefix(number, "0") {
		return "", ErrInvalidWhatsApp
	}
	return "+" + number, nil
}
