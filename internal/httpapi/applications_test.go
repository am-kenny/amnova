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

	app := domain.Application{
		ID:        id,
		Company:   domain.CompanyRef{ID: in.CompanyID, Name: s.companies[c].Name},
		Role:      in.Role,
		Status:    in.Status,
		AppliedAt: in.AppliedAt,
		Notes:     in.Notes,
		CreatedAt: now,
		Postings:  postings,
	}
	if in.ReferredBy != nil {
		app.ReferredBy = s.personRef(*in.ReferredBy)
	}

	return app, nil
}

// personRef returns the person with the name filled in, as the store reads it back
func (s *fakeStore) personRef(id int64) *domain.PersonRef {
	ref := &domain.PersonRef{ID: id}
	for _, p := range s.people {
		if p.ID == id {
			ref.Name = p.Name
		}
	}
	return ref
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
	if app.ReferredBy != nil {
		app.ReferredBy = s.personRef(app.ReferredBy.ID)
	}

	s.apps[i] = app
	return app, nil
}

func (s *fakeStore) DeleteApplication(_ context.Context, id int64) error {
	i := slices.IndexFunc(s.apps, func(a domain.Application) bool { return a.ID == id })
	if i < 0 {
		return domain.ErrNotFound
	}

	s.apps = slices.Delete(s.apps, i, i+1)
	return nil
}

func TestCreateApplication(t *testing.T) {
	store := &fakeStore{
		companies: []domain.Company{{ID: 1, Name: "Aperture Science"}},
		people:    []domain.Person{{ID: 1, Name: "Jane Doe"}},
	}

	rec := do(t, store, http.MethodPost, "/api/v1/applications",
		`{"company_id":1,"role":" DevOps Engineer ","status":"applied","referred_by":1,"notes":" Some notes ","postings":[{"url":" https://jobs.example.com/1 "}]}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Application
	decode(t, rec, "application/json", &got)

	want := oapi.Application{
		Id:         1,
		Company:    oapi.CompanyRef{Id: 1, Name: "Aperture Science"},
		Role:       "DevOps Engineer",
		Status:     oapi.StatusApplied,
		AppliedAt:  &now,
		ReferredBy: &oapi.PersonRef{Id: 1, Name: "Jane Doe"},
		Notes:      new("Some notes"),
		CreatedAt:  now,
		Postings:   []oapi.Posting{{Id: 1, ApplicationId: new(int64(1)), Url: "https://jobs.example.com/1", CreatedAt: now}},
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
		`{"company_id":2,"role":"SRE","status":"interviewing","notes":"Some notes"}`)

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
		Notes:     new("Some notes"),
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

func TestUpdateApplicationReferrer(t *testing.T) {
	tests := []struct {
		name string
		body string
		want *oapi.PersonRef
	}{
		{"left out stays", `{"role":"SRE"}`, &oapi.PersonRef{Id: 1, Name: "Jane Doe"}},
		{"another person", `{"referred_by":2}`, &oapi.PersonRef{Id: 2, Name: "John Doe"}},
		{"null clears", `{"referred_by":null}`, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{
				people: []domain.Person{{ID: 1, Name: "Jane Doe"}, {ID: 2, Name: "John Doe"}},
				apps:   []domain.Application{{ID: 1, Status: domain.StatusSaved, ReferredBy: &domain.PersonRef{ID: 1, Name: "Jane Doe"}}},
			}

			rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", tt.body)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
			}

			var got oapi.Application
			decode(t, rec, "application/json", &got)

			if !reflect.DeepEqual(got.ReferredBy, tt.want) {
				t.Errorf("referred_by = %+v, want %+v", got.ReferredBy, tt.want)
			}
		})
	}
}

func TestUpdateApplicationInvalid(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"unknown status", `{"status":"ghosted"}`, map[string]string{"status": "must be a valid status"}},
		{"zero does not clear the referrer", `{"referred_by":0}`, map[string]string{"referred_by": "unknown person"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{apps: []domain.Application{{ID: 1, Status: domain.StatusApplied}}}

			rec := do(t, store, http.MethodPatch, "/api/v1/applications/1", tt.body)

			got := wantProblem(t, rec, http.StatusUnprocessableEntity, "validation_failed")
			if got.Errors == nil || !reflect.DeepEqual(*got.Errors, tt.want) {
				t.Errorf("errors = %v, want %v", got.Errors, tt.want)
			}
		})
	}
}

func TestUpdateApplicationNotFound(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodPatch, "/api/v1/applications/42", `{"status":"interviewing"}`)

	wantProblem(t, rec, http.StatusNotFound, "not_found")
}

func TestDeleteApplication(t *testing.T) {
	store := &fakeStore{apps: []domain.Application{{ID: 1}}}

	rec := do(t, store, http.MethodDelete, "/api/v1/applications/1", "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
	if len(store.apps) != 0 {
		t.Errorf("%d applications left, want 0", len(store.apps))
	}

	rec = do(t, store, http.MethodDelete, "/api/v1/applications/1", "")
	wantProblem(t, rec, http.StatusNotFound, "not_found")
}
