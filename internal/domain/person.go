package domain

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrPersonExists is returned on duplicate url or email.
	ErrPersonExists = errors.New("person already exists")

	// ErrPersonInUse is returned when deleting a person who referred an application.
	ErrPersonInUse = errors.New("person referred an application")
)

// PersonInput is the data entered for a person. An empty string means the field is not set.
type PersonInput struct {
	Name        string
	CompanyID   *int64
	Email       string
	Phone       string
	LinkedInURL string
	Notes       string
	IsReferrer  bool
}

// Validate checks the input and returns a cleaned copy.
// It returns FieldErrors listing every problem.
func (in PersonInput) Validate() (PersonInput, error) {
	errs := FieldErrors{}

	out := PersonInput{
		Name:        strings.TrimSpace(in.Name),
		CompanyID:   in.CompanyID,
		Email:       strings.ToLower(strings.TrimSpace(in.Email)),
		Phone:       strings.TrimSpace(in.Phone),
		LinkedInURL: strings.ToLower(strings.TrimSpace(in.LinkedInURL)),
		Notes:       strings.TrimSpace(in.Notes),
		IsReferrer:  in.IsReferrer,
	}

	if out.Name == "" {
		errs["name"] = "required"
	}

	if out.LinkedInURL != "" {
		if problem := checkURL(out.LinkedInURL); problem != "" {
			errs["linkedin_url"] = problem
		} else if !isLinkedIn(out.LinkedInURL) {
			errs["linkedin_url"] = "must be a LinkedIn URL"
		}
	}

	if len(errs) > 0 {
		return PersonInput{}, errs
	}

	return out, nil
}

// isLinkedIn checks if a URL host is linkedin.com or one of its subdomains.
func isLinkedIn(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}

	host := strings.ToLower(u.Hostname())
	return host == "linkedin.com" || strings.HasSuffix(host, ".linkedin.com")
}

// Person is a stored person.
type Person struct {
	ID          int64
	Name        string
	Company     *CompanyRef
	Email       string
	Phone       string
	LinkedInURL string
	Notes       string
	IsReferrer  bool
	CreatedAt   time.Time
}

// PersonRef points to a person and carries their name for display.
type PersonRef struct {
	ID   int64
	Name string
}
