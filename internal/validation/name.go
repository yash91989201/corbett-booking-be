package validation

import (
	"errors"
	"strings"
	"unicode"
)

// ValidateName validates profile name
func ValidateName(name string) error {
	if strings.ContainsFunc(name, unicode.IsControl) {
		return errors.New("name cannot contain control characters")
	}
	trimmed := strings.TrimSpace(name)

	if trimmed == "" {
		return errors.New("name is required")
	}

	if len(trimmed) > 100 {
		return errors.New("name is too long (max 100 characters)")
	}
	return nil
}
