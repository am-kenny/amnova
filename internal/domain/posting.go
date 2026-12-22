package domain

import (
	"errors"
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

	if problem := checkURL(out.URL); problem != "" {
		errs["url"] = problem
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
