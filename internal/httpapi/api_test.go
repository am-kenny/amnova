package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// now is the API clock in these tests
var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

// errStore is the error failingStore returns
var errStore = errors.New("database is locked")

// fakeStore simulates store
type fakeStore struct {
	created   []domain.ApplicationInput
	apps      []domain.Application
	companies []domain.Company
	postings  []domain.Posting
}

// failingStore fails to list applications
type failingStore struct{ *fakeStore }

func (failingStore) ListApplications(context.Context) ([]domain.Application, error) {
	return nil, errStore
}

// do sends one request to the API and returns the response
func do(t *testing.T, store httpapi.Store, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	httpapi.NewAPI(store, func() time.Time { return now }).ServeHTTP(rec, req)
	return rec
}

// decode reads the JSON body into v, checking the content type first
func decode(t *testing.T, rec *httptest.ResponseRecorder, wantType string, v any) {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != wantType {
		t.Fatalf("Content-Type = %q, want %q", got, wantType)
	}
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode body: %v", err)
	}
}

// wantProblem checks that the response is a problem with the status and code
func wantProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) oapi.Problem {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d: %s", rec.Code, status, rec.Body)
	}

	var got oapi.Problem
	decode(t, rec, "application/problem+json", &got)

	if got.Code != code {
		t.Errorf("code = %q, want %q", got.Code, code)
	}

	return got
}

func TestInternalError(t *testing.T) {
	// Capture the log to see the cause there
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })

	rec := do(t, failingStore{&fakeStore{}}, http.MethodGet, "/api/v1/applications", "")

	if strings.Contains(rec.Body.String(), errStore.Error()) {
		t.Errorf("body shows the cause: %s", rec.Body)
	}
	wantProblem(t, rec, http.StatusInternalServerError, "internal_error")
	if !strings.Contains(logs.String(), errStore.Error()) {
		t.Errorf("log misses the cause: %s", &logs)
	}
}

func TestBadRequest(t *testing.T) {
	tests := []struct {
		name, method, path, body string
	}{
		{"malformed JSON", http.MethodPost, "/api/v1/applications", `{"role":`},
		{"id not a number", http.MethodPatch, "/api/v1/applications/abc", `{"role":"SRE"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeStore{}, tt.method, tt.path, tt.body)

			wantProblem(t, rec, http.StatusBadRequest, "bad_request")
		})
	}
}

func TestUnknownRoute(t *testing.T) {
	tests := []struct {
		name, method, path string
	}{
		{"unknown path", http.MethodGet, "/api/v1/jobs"},
		// The catch-all answers a wrong method too, so it gets a 404 instead of a 405
		{"wrong method", http.MethodDelete, "/api/v1/applications"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeStore{}, tt.method, tt.path, "")

			wantProblem(t, rec, http.StatusNotFound, "not_found")
		})
	}
}
