package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	// ErrCompanyExists is returned on duplicate name.
	ErrCompanyExists = errors.New("company already exists")

	// ErrCompanyInUse is returned when deleting a company in use.
	ErrCompanyInUse = errors.New("company has applications")
)

// CompanyInput is the data entered for a new company.
type CompanyInput struct {
	Name string
}

// Validate checks the input and returns a cleaned copy.
// It returns FieldErrors listing every problem.
func (in CompanyInput) Validate() (CompanyInput, error) {
	errs := FieldErrors{}

	out := CompanyInput{
		Name: strings.TrimSpace(in.Name),
	}

	if out.Name == "" {
		errs["name"] = "required"
	}

	if len(errs) > 0 {
		return CompanyInput{}, errs
	}

	return out, nil
}

// Company is a stored company.
type Company struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

// CompanyUpdate holds the fields to change.
type CompanyUpdate struct {
	Name *string
}

// Update applies u to the company.
// Returns FieldErrors listing every problem and leaves the company unchanged if problems are present.
func (c *Company) Update(u CompanyUpdate) error {
	errs := FieldErrors{}
	next := *c

	if u.Name != nil {
		next.Name = strings.TrimSpace(*u.Name)
		if next.Name == "" {
			errs["name"] = "required"
		}
	}

	if len(errs) > 0 {
		return errs
	}

	*c = next
	return nil
}

// CompanyRef points to a company and carries its name for display.
type CompanyRef struct {
	ID   int64
	Name string
}
