package httpapi_test

import (
	"encoding/json"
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

// fakeStore simulates store
type fakeStore struct {
	created   []domain.ApplicationInput
	apps      []domain.Application
	companies []domain.Company
	postings  []domain.Posting
}

// do sends one request to the API and returns the response
func do(t *testing.T, store *fakeStore, method, path, body string) *httptest.ResponseRecorder {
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
