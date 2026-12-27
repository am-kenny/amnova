package domain

import (
	"strconv"
	"strings"
	"time"
)

// ApplicationInput is the data entered for a new application.
type ApplicationInput struct {
	CompanyID   int64
	Role        string
	Status      Status
	AppliedAt   *time.Time
	ReferredBy  *int64
	Notes       string
	PostingURLs []string
}

// Validate checks the input and returns a cleaned copy.
// It returns FieldErrors listing every problem.
func (in ApplicationInput) Validate(now time.Time) (ApplicationInput, error) {
	now = now.UTC()
	errs := FieldErrors{}

	out := ApplicationInput{
		CompanyID:  in.CompanyID,
		Role:       strings.TrimSpace(in.Role),
		Status:     in.Status,
		ReferredBy: in.ReferredBy,
		Notes:      strings.TrimSpace(in.Notes),
	}

	if out.CompanyID == 0 {
		errs["company_id"] = "required"
	}
	if out.Role == "" {
		errs["role"] = "required"
	}

	switch in.Status {
	case StatusSaved:
		if in.AppliedAt != nil {
			errs["applied_at"] = "must be empty for a saved application"
		}
	case StatusApplied:
		appliedAt := now
		if in.AppliedAt != nil {
			appliedAt = in.AppliedAt.UTC()
		}
		if appliedAt.After(now) {
			errs["applied_at"] = "cannot be in the future"
		}
		out.AppliedAt = &appliedAt
	default:
		errs["status"] = "must be saved or applied"
	}

	seen := make(map[string]bool, len(in.PostingURLs))
	for i, link := range in.PostingURLs {
		link = strings.TrimSpace(link)
		field := "postings." + strconv.Itoa(i) + ".url"

		if problem := checkURL(link); problem != "" {
			errs[field] = problem
		} else if seen[link] {
			errs[field] = "duplicate"
		}

		seen[link] = true
		out.PostingURLs = append(out.PostingURLs, link)
	}

	if len(errs) > 0 {
		return ApplicationInput{}, errs
	}

	return out, nil
}

// Application is a stored application.
type Application struct {
	ID         int64
	Company    CompanyRef
	Role       string
	Status     Status
	AppliedAt  *time.Time
	ReferredBy *PersonRef
	Notes      string
	CreatedAt  time.Time
	Postings   []Posting
}

// ApplicationUpdate holds the fields to change. A nil field stays as it is.
type ApplicationUpdate struct {
	CompanyID  *int64
	Role       *string
	Status     *Status
	AppliedAt  *time.Time
	ReferredBy *int64
	Notes      *string
}

// Update applies u to the application.
// It returns FieldErrors listing every problem and then leaves a unchanged.
func (a *Application) Update(u ApplicationUpdate, now time.Time) error {
	errs := FieldErrors{}
	next := *a

	if u.CompanyID != nil && *u.CompanyID != a.Company.ID {
		next.Company = CompanyRef{ID: *u.CompanyID}
	}
	if u.Role != nil {
		next.Role = strings.TrimSpace(*u.Role)
		if next.Role == "" {
			errs["role"] = "required"
		}
	}
	if u.Status != nil {
		if _, err := ParseStatus(string(*u.Status)); err != nil {
			errs["status"] = "must be a valid status"
		} else {
			next.ChangeStatus(*u.Status, now)
		}
	}
	if u.AppliedAt != nil {
		appliedAt := u.AppliedAt.UTC()
		switch {
		case next.Status == StatusSaved:
			errs["applied_at"] = "must be empty for a saved application"
		case appliedAt.After(now):
			errs["applied_at"] = "cannot be in the future"
		default:
			next.AppliedAt = &appliedAt
		}
	}
	if u.ReferredBy != nil {
		next.ReferredBy = nil
		if *u.ReferredBy != 0 {
			next.ReferredBy = &PersonRef{ID: *u.ReferredBy}
		}
	}
	if u.Notes != nil {
		next.Notes = strings.TrimSpace(*u.Notes)
	}

	if len(errs) > 0 {
		return errs
	}

	*a = next
	return nil
}

// ChangeStatus changes application status and records AppliedAt, if not set.
// Resets AppliedAt if changed to StatusSaved.
func (a *Application) ChangeStatus(status Status, now time.Time) {
	a.Status = status

	switch {
	case status == StatusSaved:
		a.AppliedAt = nil
	case a.AppliedAt == nil:
		a.AppliedAt = new(now.UTC())
	}
}
