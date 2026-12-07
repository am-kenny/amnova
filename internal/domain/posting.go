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

	u, err := url.Parse(out.URL)
	switch {
	case out.URL == "":
		errs["url"] = "required"
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		errs["url"] = "must be an http or https URL"
	}

	if len(errs) > 0 {
		return PostingInput{}, errs
	}

	return out, nil
}

// Posting is a job ad at one URL.
type Posting struct {
	ID            int64
	ApplicationID *int64
	URL           string
	CreatedAt     time.Time
}
