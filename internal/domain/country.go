package domain

import (
	"errors"
	"strings"

	"golang.org/x/text/language"
)

// ErrInvalidCountryCode is returned if input is not a valid ISO 3166-1 alpha-2 code.
var ErrInvalidCountryCode = errors.New("must be a two-letter ISO country code")

// ParseCountryCode returns s as an upper-case ISO 3166-1 alpha-2 code.
func ParseCountryCode(s string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(s))

	r, err := language.ParseRegion(code)
	if err != nil || !r.IsCountry() || r.Canonicalize().String() != code {
		return "", ErrInvalidCountryCode
	}

	return code, nil
}
