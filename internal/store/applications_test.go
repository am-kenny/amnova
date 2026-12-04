package store

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
)

// created is the clock for these tests, given in Berlin time to check the UTC conversion
var created = time.Date(2026, 11, 25, 10, 0, 0, 0, time.FixedZone("CET", 60*60))

// mustCreateApplication stores a saved application at the company and returns it
func mustCreateApplication(t *testing.T, s *Store, company string) domain.Application {
	t.Helper()
	app, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		Company: company,
		Role:    "DevOps Engineer",
		Status:  domain.StatusSaved,
	}, created)
	if err != nil {
		t.Fatalf("CreateApplication(%s): %v", company, err)
	}
	return app
}

func TestCreateApplication(t *testing.T) {
	s := mustMigrate(t)
	appliedAt := created.Add(-time.Hour)

	app, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		Company:   "Aperture Science",
		Role:      "DevOps Engineer",
		Status:    domain.StatusApplied,
		AppliedAt: &appliedAt,
	}, created)
	if err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}

	// Times are stored as RFC 3339 in UTC, so they sort correctly as text
	var company, role, status, applied, createdAt string
	err = s.db.QueryRowContext(t.Context(), `
		SELECT c.name, a.role, a.status, a.applied_at, a.created_at
		FROM applications a JOIN companies c ON c.id = a.company_id
		WHERE a.id = ?`, app.ID,
	).Scan(&company, &role, &status, &applied, &createdAt)
	if err != nil {
		t.Fatalf("read application: %v", err)
	}

	got := []string{company, role, status, applied, createdAt}
	want := []string{"Aperture Science", "DevOps Engineer", "applied", "2026-11-25T08:00:00Z", "2026-11-25T09:00:00Z"}
	if !slices.Equal(got, want) {
		t.Errorf("stored %v, want %v", got, want)
	}
}

func TestCreateAndListApplications(t *testing.T) {
	s := mustMigrate(t)
	later := created.Add(time.Hour).UTC()

	inputs := []domain.ApplicationInput{
		{Company: "Aperture Science", Role: "DevOps Engineer", Status: domain.StatusSaved},
		{Company: "Black Mesa", Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &later},
	}
	clocks := []time.Time{created, later}

	apps := make([]domain.Application, len(inputs))
	for i, in := range inputs {
		app, err := s.CreateApplication(t.Context(), in, clocks[i])
		if err != nil {
			t.Fatalf("CreateApplication(%s): %v", in.Company, err)
		}
		apps[i] = app
	}

	// Times come back in UTC
	want := []domain.Application{
		{ID: apps[0].ID, Company: domain.CompanyRef{ID: apps[0].Company.ID, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusSaved, CreatedAt: created.UTC()},
		{ID: apps[1].ID, Company: domain.CompanyRef{ID: apps[1].Company.ID, Name: "Black Mesa"}, Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &later, CreatedAt: later},
	}
	if !reflect.DeepEqual(apps, want) {
		t.Errorf("CreateApplication returned\n%+v\nwant\n%+v", apps, want)
	}

	got, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}

	// Newest first
	if !reflect.DeepEqual(got, []domain.Application{want[1], want[0]}) {
		t.Errorf("ListApplications =\n%+v\nwant\n%+v", got, []domain.Application{want[1], want[0]})
	}
	if apps[0].Company.ID == apps[1].Company.ID {
		t.Errorf("both applications have company %d, want two companies", apps[0].Company.ID)
	}
}

func TestCreateApplicationKeepsCompanySpelling(t *testing.T) {
	s := mustMigrate(t)

	first := mustCreateApplication(t, s, "Aperture Science")
	second := mustCreateApplication(t, s, "APERTURE SCIENCE")

	// The second name matches the first company, which keeps its spelling
	if second.Company != first.Company {
		t.Errorf("second application company = %+v, want %+v", second.Company, first.Company)
	}
}

func TestCreateApplicationIsAtomic(t *testing.T) {
	s := mustMigrate(t)

	// An unknown status passes the company upsert but fails the insert
	_, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		Company: "Black Mesa",
		Role:    "DevOps Engineer",
		Status:  "unknown_status",
	}, created)
	if err == nil {
		t.Fatal("CreateApplication: want an error, got nil")
	}

	var n int
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM companies").Scan(&n); err != nil {
		t.Fatalf("count companies: %v", err)
	}
	if n != 0 {
		t.Errorf("companies = %d, want 0: the failed insert must roll back the company", n)
	}
}

func TestUpdateApplication(t *testing.T) {
	s := mustMigrate(t)
	app := mustCreateApplication(t, s, "Aperture Science")
	other := mustCreateApplication(t, s, "Black Mesa")
	applied := created.Add(time.Hour).UTC()

	got, err := s.UpdateApplication(t.Context(), app.ID, domain.ApplicationUpdate{
		CompanyID: &other.Company.ID,
		Role:      new("SRE"),
		Status:    new(domain.StatusApplied),
	}, applied)
	if err != nil {
		t.Fatalf("UpdateApplication: %v", err)
	}

	// Every changed column is stored, and the new company's name is read back
	want := app
	want.Company = other.Company
	want.Role = "SRE"
	want.Status = domain.StatusApplied
	want.AppliedAt = &applied
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UpdateApplication =\n%+v\nwant\n%+v", got, want)
	}

	stored, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if !reflect.DeepEqual(stored, []domain.Application{other, want}) {
		t.Errorf("stored =\n%+v\nwant\n%+v", stored, []domain.Application{other, want})
	}
}

func TestUpdateApplicationUnknownCompany(t *testing.T) {
	s := mustMigrate(t)
	app := mustCreateApplication(t, s, "Aperture Science")

	_, err := s.UpdateApplication(t.Context(), app.ID, domain.ApplicationUpdate{CompanyID: new(int64(42))}, created)

	got, ok := errors.AsType[domain.FieldErrors](err)
	if !ok || !maps.Equal(got, domain.FieldErrors{"company_id": "unknown company"}) {
		t.Fatalf("UpdateApplication error = %v, want company_id: unknown company", err)
	}

	stored, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if !reflect.DeepEqual(stored, []domain.Application{app}) {
		t.Errorf("stored =\n%+v\nwant it unchanged\n%+v", stored, app)
	}
}

func TestUpdateApplicationNotFound(t *testing.T) {
	s := mustMigrate(t)

	_, err := s.UpdateApplication(t.Context(), 42, domain.ApplicationUpdate{Role: new("SRE")}, created)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("UpdateApplication error = %v, want ErrNotFound", err)
	}
}
