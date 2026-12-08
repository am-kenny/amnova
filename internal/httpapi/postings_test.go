package httpapi_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

func (s *fakeStore) CreatePosting(_ context.Context, in domain.PostingInput, now time.Time) (domain.Posting, error) {
	// The application must exist and not have the URL yet
	if !slices.ContainsFunc(s.apps, func(a domain.Application) bool { return a.ID == in.ApplicationID }) {
		return domain.Posting{}, domain.FieldErrors{"application_id": "unknown application"}
	}
	if slices.ContainsFunc(s.postings, func(p domain.Posting) bool { return *p.ApplicationID == in.ApplicationID && p.URL == in.URL }) {
		return domain.Posting{}, domain.ErrPostingExists
	}

	p := domain.Posting{ID: int64(len(s.postings) + 1), ApplicationID: new(in.ApplicationID), URL: in.URL, CreatedAt: now}
	s.postings = append(s.postings, p)
	return p, nil
}

func (s *fakeStore) DeletePosting(_ context.Context, id int64) error {
	i := slices.IndexFunc(s.postings, func(p domain.Posting) bool { return p.ID == id })
	if i < 0 {
		return domain.ErrNotFound
	}

	s.postings = slices.Delete(s.postings, i, i+1)
	return nil
}

func TestCreatePosting(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{{ID: 1}}}

	rec := do(t, store, http.MethodPost, "/api/v1/postings", `{"application_id":1,"url":" https://jobs.example.com/1 "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Posting
	decode(t, rec, "application/json", &got)

	want := oapi.Posting{Id: 1, ApplicationId: new(int64(1)), Url: "https://jobs.example.com/1", CreatedAt: now}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestCreatePostingErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		status     int
		code       string
		wantErrors map[string]string
	}{
		{
			name:       "invalid",
			body:       `{"application_id":0,"url":"jobs.example.com/1"}`,
			status:     http.StatusUnprocessableEntity,
			code:       "validation_failed",
			wantErrors: map[string]string{"application_id": "required", "url": "must be an http or https URL"},
		},
		{
			name:       "unknown application",
			body:       `{"application_id":42,"url":"https://jobs.example.com/1"}`,
			status:     http.StatusUnprocessableEntity,
			code:       "validation_failed",
			wantErrors: map[string]string{"application_id": "unknown application"},
		},
		{
			name:   "same URL twice",
			body:   `{"application_id":1,"url":"https://jobs.example.com/1"}`,
			status: http.StatusConflict,
			code:   "posting_exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{
				apps:     []domain.Application{{ID: 1}},
				postings: []domain.Posting{{ID: 1, ApplicationID: new(int64(1)), URL: "https://jobs.example.com/1"}},
			}

			rec := do(t, store, http.MethodPost, "/api/v1/postings", tt.body)

			got := wantProblem(t, rec, tt.status, tt.code)
			if tt.wantErrors != nil && (got.Errors == nil || !reflect.DeepEqual(*got.Errors, tt.wantErrors)) {
				t.Errorf("errors = %v, want %v", got.Errors, tt.wantErrors)
			}
			if len(store.postings) != 1 {
				t.Errorf("stored %d postings, want 1", len(store.postings))
			}
		})
	}
}

func TestDeletePosting(t *testing.T) {
	store := &fakeStore{postings: []domain.Posting{{ID: 1, ApplicationID: new(int64(1)), URL: "https://jobs.example.com/1"}}}

	rec := do(t, store, http.MethodDelete, "/api/v1/postings/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
	if len(store.postings) != 0 {
		t.Errorf("stored %d postings, want 0", len(store.postings))
	}

	rec = do(t, store, http.MethodDelete, "/api/v1/postings/1", "")
	wantProblem(t, rec, http.StatusNotFound, "not_found")
}
