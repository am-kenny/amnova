package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

func (s *fakeStore) CreateCompany(_ context.Context, in domain.CompanyInput, now time.Time) (domain.Company, error) {
	if s.companyNamed(in.Name, 0) {
		return domain.Company{}, domain.ErrCompanyExists
	}

	c := domain.Company{ID: int64(len(s.companies) + 1), Name: in.Name, CreatedAt: now}
	s.companies = append(s.companies, c)
	return c, nil
}

func (s *fakeStore) ListCompanies(context.Context) ([]domain.Company, error) {
	return s.companies, nil
}

func (s *fakeStore) GetCompany(_ context.Context, id int64) (domain.Company, error) {
	for _, c := range s.companies {
		if c.ID == id {
			return c, nil
		}
	}
	return domain.Company{}, domain.ErrNotFound
}

func (s *fakeStore) UpdateCompany(_ context.Context, id int64, u domain.CompanyUpdate, _ time.Time) (domain.Company, error) {
	for i := range s.companies {
		if s.companies[i].ID != id {
			continue
		}

		c := s.companies[i]
		if err := c.Update(u); err != nil {
			return domain.Company{}, err
		}
		if s.companyNamed(c.Name, id) {
			return domain.Company{}, domain.ErrCompanyExists
		}

		s.companies[i] = c
		return c, nil
	}
	return domain.Company{}, domain.ErrNotFound
}

func (s *fakeStore) DeleteCompany(_ context.Context, id int64) error {
	i := slices.IndexFunc(s.companies, func(c domain.Company) bool { return c.ID == id })
	if i < 0 {
		return domain.ErrNotFound
	}

	name := s.companies[i].Name
	if slices.ContainsFunc(s.apps, func(a domain.Application) bool { return a.Company == name }) {
		return domain.ErrCompanyInUse
	}

	s.companies = slices.Delete(s.companies, i, i+1)
	return nil
}

// companyNamed reports whether a company other than skipID has the name, ignoring case
func (s *fakeStore) companyNamed(name string, skipID int64) bool {
	return slices.ContainsFunc(s.companies, func(c domain.Company) bool {
		return c.ID != skipID && strings.EqualFold(c.Name, name)
	})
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

func TestCreateCompany(t *testing.T) {
	store := &fakeStore{}

	rec := do(t, store, http.MethodPost, "/api/v1/companies", `{"name":" Aperture Science "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Company
	decode(t, rec, "application/json", &got)

	want := oapi.Company{Id: 1, Name: "Aperture Science", CreatedAt: now}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
	if len(store.companies) != 1 {
		t.Errorf("stored %d companies, want 1", len(store.companies))
	}
}

func TestCreateCompanyInvalid(t *testing.T) {
	store := &fakeStore{}

	rec := do(t, store, http.MethodPost, "/api/v1/companies", `{"name":"  "}`)

	got := wantProblem(t, rec, http.StatusUnprocessableEntity, "validation_failed")
	want := map[string]string{"name": "required"}
	if got.Errors == nil || !reflect.DeepEqual(*got.Errors, want) {
		t.Errorf("errors = %v, want %v", got.Errors, want)
	}
	if len(store.companies) != 0 {
		t.Errorf("stored %d companies, want 0", len(store.companies))
	}
}

func TestCreateCompanyExists(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}}}

	rec := do(t, store, http.MethodPost, "/api/v1/companies", `{"name":"aperture science"}`)

	wantProblem(t, rec, http.StatusConflict, "company_exists")
	if len(store.companies) != 1 {
		t.Errorf("stored %d companies, want 1", len(store.companies))
	}
}

func TestListCompanies(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{
		{ID: 2, Name: "Aperture Science", CreatedAt: now},
		{ID: 1, Name: "Black Mesa", CreatedAt: now},
	}}

	rec := do(t, store, http.MethodGet, "/api/v1/companies", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []oapi.Company
	decode(t, rec, "application/json", &got)

	want := []oapi.Company{
		{Id: 2, Name: "Aperture Science", CreatedAt: now},
		{Id: 1, Name: "Black Mesa", CreatedAt: now},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestListCompaniesEmpty(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodGet, "/api/v1/companies", "")

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
}

func TestGetCompany(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}}}

	rec := do(t, store, http.MethodGet, "/api/v1/companies/1", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Company
	decode(t, rec, "application/json", &got)

	want := oapi.Company{Id: 1, Name: "Aperture Science", CreatedAt: now}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestGetCompanyNotFound(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodGet, "/api/v1/companies/42", "")

	wantProblem(t, rec, http.StatusNotFound, "not_found")
}

func TestUpdateCompany(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}}}

	rec := do(t, store, http.MethodPatch, "/api/v1/companies/1", `{"name":" Aperture Laboratories "}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Company
	decode(t, rec, "application/json", &got)

	want := oapi.Company{Id: 1, Name: "Aperture Laboratories", CreatedAt: now}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestUpdateCompanyErrors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{"unknown id", "/api/v1/companies/42", `{"name":"Black Mesa"}`, http.StatusNotFound, "not_found"},
		{"name of another company", "/api/v1/companies/1", `{"name":"BLACK MESA"}`, http.StatusConflict, "company_exists"},
		{"blank name", "/api/v1/companies/1", `{"name":" "}`, http.StatusUnprocessableEntity, "validation_failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{companies: []domain.Company{
				{ID: 1, Name: "Aperture Science", CreatedAt: now},
				{ID: 2, Name: "Black Mesa", CreatedAt: now},
			}}

			rec := do(t, store, http.MethodPatch, tt.path, tt.body)

			wantProblem(t, rec, tt.wantStatus, tt.wantCode)
			if got := store.companies[0].Name; got != "Aperture Science" {
				t.Errorf("stored name = %q, want it unchanged", got)
			}
		})
	}
}

func TestDeleteCompany(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}}}

	rec := do(t, store, http.MethodDelete, "/api/v1/companies/1", "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body = %s, want it empty", rec.Body)
	}
	if len(store.companies) != 0 {
		t.Errorf("stored %d companies, want 0", len(store.companies))
	}
}

func TestDeleteCompanyNotFound(t *testing.T) {
	rec := do(t, &fakeStore{}, http.MethodDelete, "/api/v1/companies/42", "")

	wantProblem(t, rec, http.StatusNotFound, "not_found")
}

func TestDeleteCompanyInUse(t *testing.T) {
	store := &fakeStore{
		companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}},
		apps:      []domain.Application{{ID: 1, Company: "Aperture Science", Role: "DevOps Engineer", Status: domain.StatusSaved, CreatedAt: now}},
	}

	rec := do(t, store, http.MethodDelete, "/api/v1/companies/1", "")

	wantProblem(t, rec, http.StatusConflict, "company_in_use")
	if len(store.companies) != 1 {
		t.Errorf("stored %d companies, want 1", len(store.companies))
	}
}
