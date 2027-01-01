package domain_test

import (
	"errors"
	"maps"
	"testing"

	"github.com/am-kenny/amnova/internal/domain"
)

func TestValidatePosting(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"spaces", " https://jobs.example.com/1?gh_jid=1\n", "https://jobs.example.com/1?gh_jid=1"},
		{"LinkedIn search", "https://www.linkedin.com/jobs/search-results/?currentJobId=4507350989&refId=1&keywords=DevOps", "https://www.linkedin.com/jobs/view/4507350989/"},
		{"LinkedIn job page", "https://www.linkedin.com/jobs/view/4507350989/?trackingId=1", "https://www.linkedin.com/jobs/view/4507350989/"},
		{"LinkedIn without a job", "https://www.linkedin.com/jobs/search/?keywords=DevOps", "https://www.linkedin.com/jobs/search/?keywords=DevOps"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.PostingInput{ApplicationID: 1, URL: tt.url}.Validate()
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}

			want := domain.PostingInput{ApplicationID: 1, URL: tt.want}
			if got != want {
				t.Errorf("Validate = %+v, want %+v", got, want)
			}
		})
	}
}

func TestValidatePostingErrors(t *testing.T) {
	tests := []struct {
		name string
		in   domain.PostingInput
		want domain.FieldErrors
	}{
		{"everything missing", domain.PostingInput{URL: " "}, domain.FieldErrors{"application_id": "required", "url": "required"}},
		{"no scheme", domain.PostingInput{ApplicationID: 1, URL: "jobs.example.com/1"}, domain.FieldErrors{"url": "must be an http or https URL"}},
		{"other scheme", domain.PostingInput{ApplicationID: 1, URL: "ftp://jobs.example.com/1"}, domain.FieldErrors{"url": "must be an http or https URL"}},
		{"no host", domain.PostingInput{ApplicationID: 1, URL: "https:///jobs/1"}, domain.FieldErrors{"url": "must be an http or https URL"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.in.Validate()

			var got domain.FieldErrors
			if !errors.As(err, &got) {
				t.Fatalf("Validate error = %v, want FieldErrors", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("Validate errors = %v, want %v", got, tt.want)
			}
		})
	}
}
