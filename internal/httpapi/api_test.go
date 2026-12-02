package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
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
}

func (s *fakeStore) CreateApplication(_ context.Context, in domain.ApplicationInput, _ time.Time) (int64, error) {
	s.created = append(s.created, in)
	return int64(len(s.created)), nil
}

func (s *fakeStore) ListApplications(context.Context) ([]domain.Application, error) {
	return s.apps, nil
}

func (s *fakeStore) ChangeApplicationStatus(_ context.Context, id int64, status domain.Status, _ time.Time) (domain.Application, error) {
	for i := range s.apps {
		if s.apps[i].ID == id {
			s.apps[i].Status = status
			return s.apps[i], nil
		}
	}
	return domain.Application{}, domain.ErrNotFound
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

func TestCreateApplication(t *testing.T) {
	store := &fakeStore{}

	rec := do(t, store, http.MethodPost, "/api/v1/applications",
		`{"company":" Aperture Science ","role":"DevOps Engineer","status":"applied"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := oapi.Application{
		Id:        1,
		Company:   "Aperture Science",
		Role:      "DevOps Engineer",
		Status:    oapi.StatusApplied,
		AppliedAt: &now,
		CreatedAt: now,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
	if len(store.created) != 1 {
		t.Errorf("stored %d applications, want 1", len(store.created))
	}
}

func TestCreateApplicationInvalid(t *testing.T) {
	store := &fakeStore{}

	rec := do(t, store, http.MethodPost, "/api/v1/applications", `{"company":"","role":"  ","status":"offer"}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	var got oapi.Problem
	decode(t, rec, "application/problem+json", &got)

	if got.Code != "validation_failed" {
		t.Errorf("code = %q, want validation_failed", got.Code)
	}
	want := map[string]string{"company": "required", "role": "required", "status": "must be saved or applied"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
	if len(store.created) != 0 {
		t.Errorf("stored %d applications, want 0", len(store.created))
	}
}

func TestListApplications(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{
		{ID: 2, Company: "Black Mesa", Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &now, CreatedAt: now},
		{ID: 1, Company: "Aperture Science", Role: "DevOps Engineer", Status: domain.StatusSaved, CreatedAt: now},
	}}

	rec := do(t, store, http.MethodGet, "/api/v1/applications", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []oapi.Application
	decode(t, rec, "application/json", &got)

	want := []oapi.Application{
		{Id: 2, Company: "Black Mesa", Role: "Platform Engineer", Status: oapi.StatusApplied, AppliedAt: &now, CreatedAt: now},
		{Id: 1, Company: "Aperture Science", Role: "DevOps Engineer", Status: oapi.StatusSaved, CreatedAt: now},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestListApplicationsEmpty(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodGet, "/api/v1/applications", "")

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestUpdateApplication(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{
		{ID: 1, Company: "Aperture Science", Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &now, CreatedAt: now},
	}}

	rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", `{"status":"interviewing"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := oapi.Application{
		Id:        1,
		Company:   "Aperture Science",
		Role:      "DevOps Engineer",
		Status:    oapi.StatusInterviewing,
		AppliedAt: &now,
		CreatedAt: now,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestUpdateApplicationNotFound(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodPatch, "/api/v1/applications/42", `{"status":"interviewing"}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var got oapi.Problem
	decode(t, rec, "application/problem+json", &got)

	if got.Code != "not_found" {
		t.Errorf("code = %q, want not_found", got.Code)
	}
}

func TestUpdateApplicationInvalidStatus(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{{ID: 1, Status: domain.StatusApplied}}}

	rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", `{"status":"ghosted"}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	var got oapi.Problem
	decode(t, rec, "application/problem+json", &got)

	want := map[string]string{"status": "must be a valid status"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
	if got := store.apps[0].Status; got != domain.StatusApplied {
		t.Errorf("stored status = %q, want it unchanged", got)
	}
}
