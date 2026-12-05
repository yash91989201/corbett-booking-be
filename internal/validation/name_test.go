package validation

import "testing"

func TestValidateNameRejectsControlCharacters(t *testing.T) {
	for _, name := range []string{"Jane\nDoe", "Jane\rDoe", "Jane\tDoe", "Jane Doe\n"} {
		if err := ValidateName(name); err == nil {
			t.Fatalf("ValidateName(%q) error = nil", name)
		}
	}
}
