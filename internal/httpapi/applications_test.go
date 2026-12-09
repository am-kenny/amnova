package httpapi_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

func (s *fakeStore) CreateApplication(_ context.Context, in domain.ApplicationInput, now time.Time) (domain.Application, error) {
	// The company must exist
	c := slices.IndexFunc(s.companies, func(c domain.Company) bool { return c.ID == in.CompanyID })
	if c < 0 {
		return domain.Application{}, domain.FieldErrors{"company_id": "unknown company"}
	}

	s.created = append(s.created, in)
	id := int64(len(s.created))

	var postings []domain.Posting
	for i, link := range in.PostingURLs {
		postings = append(postings, domain.Posting{ID: int64(i + 1), ApplicationID: new(id), URL: link, CreatedAt: now})
	}

	return domain.Application{
		ID:        id,
		Company:   domain.CompanyRef{ID: in.CompanyID, Name: s.companies[c].Name},
		Role:      in.Role,
		Status:    in.Status,
		AppliedAt: in.AppliedAt,
		CreatedAt: now,
		Postings:  postings,
	}, nil
}

func (s *fakeStore) ListApplications(context.Context) ([]domain.Application, error) {
	return s.apps, nil
}

func (s *fakeStore) UpdateApplication(_ context.Context, id int64, u domain.ApplicationUpdate, now time.Time) (domain.Application, error) {
	i := slices.IndexFunc(s.apps, func(a domain.Application) bool { return a.ID == id })
	if i < 0 {
		return domain.Application{}, domain.ErrNotFound
	}

	app := s.apps[i]
	if err := app.Update(u, now); err != nil {
		return domain.Application{}, err
	}

	// Fill in the company name, as the store reads it back
	for _, c := range s.companies {
		if c.ID == app.Company.ID {
			app.Company.Name = c.Name
		}
	}

	s.apps[i] = app
	return app, nil
}

func TestCreateApplication(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science"}}}

	rec := do(t, store, http.MethodPost, "/api/v1/applications",
		`{"company_id":1,"role":" DevOps Engineer ","status":"applied","postings":[{"url":" https://jobs.example.com/1 "}]}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := oapi.Application{
		Id:        1,
		Company:   oapi.CompanyRef{Id: 1, Name: "Aperture Science"},
		Role:      "DevOps Engineer",
		Status:    oapi.StatusApplied,
		AppliedAt: &now,
		CreatedAt: now,
		Postings:  []oapi.Posting{{Id: 1, ApplicationId: new(int64(1)), Url: "https://jobs.example.com/1", CreatedAt: now}},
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

	rec := do(t, store, http.MethodPost, "/api/v1/applications", `{"company_id":0,"role":"  ","status":"offer"}`)

	got := wantProblem(t, rec, http.StatusUnprocessableEntity, "validation_failed")
	want := map[string]string{"company_id": "required", "role": "required", "status": "must be saved or applied"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
	if len(store.created) != 0 {
		t.Errorf("stored %d applications, want 0", len(store.created))
	}
}

func TestCreateApplicationUnknownCompany(t *testing.T) {
	store := &fakeStore{}

	rec := do(t, store, http.MethodPost, "/api/v1/applications", `{"company_id":42,"role":"DevOps Engineer","status":"saved"}`)

	got := wantProblem(t, rec, http.StatusUnprocessableEntity, "validation_failed")
	want := map[string]string{"company_id": "unknown company"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
	if len(store.created) != 0 {
		t.Errorf("stored %d applications, want 0", len(store.created))
	}
}

func TestListApplications(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{
		{
			ID: 2, Company: domain.CompanyRef{ID: 2, Name: "Black Mesa"}, Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &now, CreatedAt: now,
			Postings: []domain.Posting{{ID: 7, ApplicationID: new(int64(2)), URL: "https://jobs.example.com/7", CreatedAt: now}},
		},
		{ID: 1, Company: domain.CompanyRef{ID: 1, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusSaved, CreatedAt: now},
	}}

	rec := do(t, store, http.MethodGet, "/api/v1/applications", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []oapi.Application
	decode(t, rec, "application/json", &got)

	want := []oapi.Application{
		{
			Id: 2, Company: oapi.CompanyRef{Id: 2, Name: "Black Mesa"}, Role: "Platform Engineer", Status: oapi.StatusApplied, AppliedAt: &now, CreatedAt: now,
			Postings: []oapi.Posting{{Id: 7, ApplicationId: new(int64(2)), Url: "https://jobs.example.com/7", CreatedAt: now}},
		},
		{Id: 1, Company: oapi.CompanyRef{Id: 1, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: oapi.StatusSaved, CreatedAt: now, Postings: []oapi.Posting{}},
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
	store := &fakeStore{
		companies: []domain.Company{{ID: 1, Name: "Aperture Science"}, {ID: 2, Name: "Black Mesa"}},
		apps: []domain.Application{
			{ID: 1, Company: domain.CompanyRef{ID: 1, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &now, CreatedAt: now},
		},
	}

	rec := do(t, store, http.MethodPatch, "/api/v1/applications/1",
		`{"company_id":2,"role":"SRE","status":"interviewing"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := oapi.Application{
		Id:        1,
		Company:   oapi.CompanyRef{Id: 2, Name: "Black Mesa"},
		Role:      "SRE",
		Status:    oapi.StatusInterviewing,
		AppliedAt: &now,
		CreatedAt: now,
		Postings:  []oapi.Posting{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestUpdateApplicationAppliedAt(t *testing.T) {
	store := &fakeStore{
		companies: []domain.Company{{ID: 1, Name: "Aperture Science"}},
		apps: []domain.Application{
			{ID: 1, Company: domain.CompanyRef{ID: 1, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &now, CreatedAt: now},
		},
	}

	rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", `{"applied_at":"2026-11-20T09:00:00Z"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	if got.AppliedAt == nil || !got.AppliedAt.Equal(want) {
		t.Errorf("applied_at = %v, want %v", got.AppliedAt, want)
	}
}

func TestUpdateApplicationInvalid(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{{ID: 1, Status: domain.StatusApplied}}}

	rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", `{"status":"ghosted"}`)

	got := wantProblem(t, rec, http.StatusUnprocessableEntity, "validation_failed")
	want := map[string]string{"status": "must be a valid status"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
}

func TestUpdateApplicationNotFound(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodPatch, "/api/v1/applications/42", `{"status":"interviewing"}`)

	wantProblem(t, rec, http.StatusNotFound, "not_found")
}
