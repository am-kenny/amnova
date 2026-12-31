package domain_test

import (
	"errors"
	"testing"

	"github.com/am-kenny/amnova/internal/domain"
)

func TestParseCountryCode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string // empty for an invalid code
	}{
		{"valid", "DE", "DE"},
		{"lower case and spaces", " de ", "DE"},
		{"empty", "", ""},
		{"unknown", "XX", ""},
		{"not a country", "EU", ""},
		{"alias", "UK", ""},
		{"three letters", "DEU", ""},
		{"numeric", "276", ""},
		{"name", "Germany", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ParseCountryCode(tt.input)
			if got != tt.want {
				t.Errorf("ParseCountryCode(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if invalid := errors.Is(err, domain.ErrInvalidCountryCode); invalid != (tt.want == "") {
				t.Errorf("ParseCountryCode(%q) error = %v", tt.input, err)
			}
		})
	}
}
