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

	"github.com/alexedwards/scs/v2/memstore"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// now is the API clock in these tests
var now = time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)

// password is the login password in these tests
const password = "correct horse battery staple"

// errStore is the error failingStore returns
var errStore = errors.New("database is locked")

// fakeStore simulates store
type fakeStore struct {
	created   []domain.ApplicationInput
	apps      []domain.Application
	companies []domain.Company
	postings  []domain.Posting
	people    []domain.Person
}

// failingStore fails to list applications
type failingStore struct{ *fakeStore }

func (failingStore) ListApplications(context.Context) ([]domain.Application, error) {
	return nil, errStore
}

// panickingStore panics when listing applications
type panickingStore struct{ *fakeStore }

func (panickingStore) ListApplications(context.Context) ([]domain.Application, error) {
	panic("oh no")
}

// newAPI returns the API with sessions kept in memory
func newAPI(store httpapi.Store) http.Handler {
	return httpapi.NewAPI(store, memstore.NewWithCleanupInterval(0), password, func() time.Time { return now })
}

// serve sends one request with the cookies to h and returns the response
func serve(t *testing.T, h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	h.ServeHTTP(rec, req)
	return rec
}

// do logs in to a new API, sends one request and returns the response
func do(t *testing.T, store httpapi.Store, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := newAPI(store)
	return serve(t, h, method, path, body, login(t, h))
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

// captureLogs sends the default logger to a buffer until the test ends
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	return &logs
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
	logs := captureLogs(t)

	rec := do(t, failingStore{&fakeStore{}}, http.MethodGet, "/api/v1/applications", "")

	if strings.Contains(rec.Body.String(), errStore.Error()) {
		t.Errorf("body shows the cause: %s", rec.Body)
	}
	wantProblem(t, rec, http.StatusInternalServerError, "internal_error")
	if !strings.Contains(logs.String(), errStore.Error()) {
		t.Errorf("log misses the cause: %s", logs)
	}
}

func TestPanic(t *testing.T) {
	logs := captureLogs(t)

	rec := do(t, panickingStore{&fakeStore{}}, http.MethodGet, "/api/v1/applications", "")

	wantProblem(t, rec, http.StatusInternalServerError, "internal_error")
	for _, want := range []string{`"msg":"handler panicked"`, `"panic":"oh no"`, `"msg":"request"`, `"status":500`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log misses %s: %s", want, logs)
		}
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

func TestBodyTooLarge(t *testing.T) {
	body := `{"password":"` + strings.Repeat("a", 1<<20) + `"}`

	rec := serve(t, newAPI(&fakeStore{}), http.MethodPost, "/api/v1/auth/login", body)

	wantProblem(t, rec, http.StatusRequestEntityTooLarge, "body_too_large")
}

func TestUnknownRoute(t *testing.T) {
	tests := []struct {
		name, method, path string
	}{
		{"unknown path", http.MethodGet, "/api/v1/jobs"},
		{"wrong method", http.MethodDelete, "/api/v1/applications"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeStore{}, tt.method, tt.path, "")

			wantProblem(t, rec, http.StatusNotFound, "not_found")
		})
	}
}
