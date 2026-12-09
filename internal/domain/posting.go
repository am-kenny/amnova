package domain

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

// ErrPostingExists is returned on duplicate url-application.
var ErrPostingExists = errors.New("posting already exists")

// PostingInput is the data entered for a new posting.
type PostingInput struct {
	ApplicationID int64
	URL           string
}

// Validate checks the input and returns a cleaned copy.
// It returns FieldErrors listing every problem.
func (in PostingInput) Validate() (PostingInput, error) {
	errs := FieldErrors{}

	out := PostingInput{
		ApplicationID: in.ApplicationID,
		URL:           strings.TrimSpace(in.URL),
	}

	if out.ApplicationID == 0 {
		errs["application_id"] = "required"
	}

	if problem := checkPostingURL(out.URL); problem != "" {
		errs["url"] = problem
	}

	if len(errs) > 0 {
		return PostingInput{}, errs
	}

	return out, nil
}

// checkPostingURL returns what is wrong with a posting URL, or "" if it is valid.
func checkPostingURL(s string) string {
	if s == "" {
		return "required"
	}

	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "must be an http or https URL"
	}

	return ""
}

// Posting is a job ad at one URL.
type Posting struct {
	ID            int64
	ApplicationID *int64
	URL           string
	CreatedAt     time.Time
}
