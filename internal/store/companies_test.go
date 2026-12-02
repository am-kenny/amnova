package store

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
)

// mustCreateCompany stores a company and returns its id
func mustCreateCompany(t *testing.T, s *Store, name string, now time.Time) int64 {
	t.Helper()

	c, err := s.CreateCompany(t.Context(), domain.CompanyInput{Name: name}, now)
	if err != nil {
		t.Fatalf("CreateCompany(%s): %v", name, err)
	}

	return c.ID
}

func TestCreateCompany(t *testing.T) {
	s := mustMigrate(t)

	got, err := s.CreateCompany(t.Context(), domain.CompanyInput{Name: "Aperture Science"}, created)
	if err != nil {
		t.Fatalf("CreateCompany: %v", err)
	}

	// Returned as stored, with the time back in UTC
	want := domain.Company{ID: got.ID, Name: "Aperture Science", CreatedAt: created.UTC()}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CreateCompany = %+v, want %+v", got, want)
	}

	// Times are stored as RFC 3339 in UTC, so they sort correctly as text
	var name, createdAt, updatedAt string
	err = s.db.QueryRowContext(t.Context(),
		"SELECT name, created_at, updated_at FROM companies WHERE id = ?", got.ID,
	).Scan(&name, &createdAt, &updatedAt)
	if err != nil {
		t.Fatalf("read company: %v", err)
	}

	stored := []string{name, createdAt, updatedAt}
	wantStored := []string{"Aperture Science", "2026-11-25T09:00:00Z", "2026-11-25T09:00:00Z"}
	if !slices.Equal(stored, wantStored) {
		t.Errorf("stored %v, want %v", stored, wantStored)
	}
}

func TestCreateCompanyExists(t *testing.T) {
	s := mustMigrate(t)
	mustCreateCompany(t, s, "Aperture Science", created)

	_, err := s.CreateCompany(t.Context(), domain.CompanyInput{Name: "APERTURE SCIENCE"}, created)
	if !errors.Is(err, domain.ErrCompanyExists) {
		t.Errorf("CreateCompany error = %v, want ErrCompanyExists", err)
	}
}

func TestListCompanies(t *testing.T) {
	s := mustMigrate(t)

	black := mustCreateCompany(t, s, "Black Mesa", created)
	aperture := mustCreateCompany(t, s, "aperture Science", created)

	got, err := s.ListCompanies(t.Context())
	if err != nil {
		t.Fatalf("ListCompanies: %v", err)
	}

	// Sorted by name ignoring case, times back in UTC
	want := []domain.Company{
		{ID: aperture, Name: "aperture Science", CreatedAt: created.UTC()},
		{ID: black, Name: "Black Mesa", CreatedAt: created.UTC()},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListCompanies =\n%+v\nwant\n%+v", got, want)
	}
}

func TestGetCompany(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)

	got, err := s.GetCompany(t.Context(), id)
	if err != nil {
		t.Fatalf("GetCompany: %v", err)
	}

	want := domain.Company{ID: id, Name: "Aperture Science", CreatedAt: created.UTC()}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetCompany = %+v, want %+v", got, want)
	}
}

func TestGetCompanyNotFound(t *testing.T) {
	s := mustMigrate(t)

	_, err := s.GetCompany(t.Context(), 42)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetCompany error = %v, want ErrNotFound", err)
	}
}

func TestUpdateCompany(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)
	later := created.Add(time.Hour)

	got, err := s.UpdateCompany(t.Context(), id, domain.CompanyUpdate{Name: new(" Aperture Laboratories ")}, later)
	if err != nil {
		t.Fatalf("UpdateCompany: %v", err)
	}

	want := domain.Company{ID: id, Name: "Aperture Laboratories", CreatedAt: created.UTC()}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UpdateCompany = %+v, want %+v", got, want)
	}

	var name, updatedAt string
	err = s.db.QueryRowContext(t.Context(),
		"SELECT name, updated_at FROM companies WHERE id = ?", id,
	).Scan(&name, &updatedAt)
	if err != nil {
		t.Fatalf("read company: %v", err)
	}
	if name != "Aperture Laboratories" || updatedAt != "2026-11-25T10:00:00Z" {
		t.Errorf("stored name, updated at = %q, %q, want the new name and time", name, updatedAt)
	}
}

func TestUpdateCompanyChangesCase(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "aperture science", created)

	// The name only conflicts with other companies
	got, err := s.UpdateCompany(t.Context(), id, domain.CompanyUpdate{Name: new("Aperture Science")}, created)
	if err != nil {
		t.Fatalf("UpdateCompany: %v", err)
	}
	if got.Name != "Aperture Science" {
		t.Errorf("name = %q, want %q", got.Name, "Aperture Science")
	}
}

func TestUpdateCompanyErrors(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)
	mustCreateCompany(t, s, "Black Mesa", created)

	tests := []struct {
		name   string
		id     int64
		update domain.CompanyUpdate
		want   error
	}{
		{"unknown id", 42, domain.CompanyUpdate{Name: new("Black Mesa")}, domain.ErrNotFound},
		{"name of another company", id, domain.CompanyUpdate{Name: new("BLACK MESA")}, domain.ErrCompanyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.UpdateCompany(t.Context(), tt.id, tt.update, created)
			if !errors.Is(err, tt.want) {
				t.Errorf("UpdateCompany error = %v, want %v", err, tt.want)
			}

			stored, err := s.GetCompany(t.Context(), id)
			if err != nil {
				t.Fatalf("GetCompany: %v", err)
			}
			if stored.Name != "Aperture Science" {
				t.Errorf("stored name = %q, want it unchanged", stored.Name)
			}
		})
	}
}

func TestUpdateCompanyInvalid(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)

	_, err := s.UpdateCompany(t.Context(), id, domain.CompanyUpdate{Name: new("  ")}, created)

	got, ok := errors.AsType[domain.FieldErrors](err)
	if !ok {
		t.Fatalf("UpdateCompany error = %v, want FieldErrors", err)
	}
	want := domain.FieldErrors{"name": "required"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UpdateCompany errors = %v, want %v", got, want)
	}
}

func TestDeleteCompany(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)

	if err := s.DeleteCompany(t.Context(), id); err != nil {
		t.Fatalf("DeleteCompany: %v", err)
	}

	_, err := s.GetCompany(t.Context(), id)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetCompany after delete error = %v, want ErrNotFound", err)
	}
}

func TestDeleteCompanyNotFound(t *testing.T) {
	s := mustMigrate(t)

	err := s.DeleteCompany(t.Context(), 42)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("DeleteCompany error = %v, want ErrNotFound", err)
	}
}

func TestDeleteCompanyInUse(t *testing.T) {
	s := mustMigrate(t)
	id := mustCreateCompany(t, s, "Aperture Science", created)

	_, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		Company: "Aperture Science",
		Role:    "DevOps Engineer",
		Status:  domain.StatusSaved,
	}, created)
	if err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}

	err = s.DeleteCompany(t.Context(), id)
	if !errors.Is(err, domain.ErrCompanyInUse) {
		t.Errorf("DeleteCompany error = %v, want ErrCompanyInUse", err)
	}

	if _, err := s.GetCompany(t.Context(), id); err != nil {
		t.Errorf("GetCompany after failed delete: %v", err)
	}
}
