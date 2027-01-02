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

// mustCreateApplication stores a saved application at a new company and returns it
func mustCreateApplication(t *testing.T, s *Store, company string) domain.Application {
	t.Helper()
	app, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		CompanyID: mustCreateCompany(t, s, company, created),
		Role:      "DevOps Engineer",
		Status:    domain.StatusSaved,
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
		CompanyID: mustCreateCompany(t, s, "Aperture Science", created),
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

	aperture := mustCreateCompany(t, s, "Aperture Science", created)
	blackMesa := mustCreateCompany(t, s, "Black Mesa", created)

	inputs := []domain.ApplicationInput{
		{CompanyID: aperture, Role: "DevOps Engineer", Status: domain.StatusSaved},
		{CompanyID: blackMesa, Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &later, Notes: "Some note", PostingURLs: []string{greenhouseURL}},
	}
	clocks := []time.Time{created, later}

	apps := make([]domain.Application, len(inputs))
	for i, in := range inputs {
		app, err := s.CreateApplication(t.Context(), in, clocks[i])
		if err != nil {
			t.Fatalf("CreateApplication(%d): %v", in.CompanyID, err)
		}
		apps[i] = app
	}

	// Times come back in UTC
	want := []domain.Application{
		{ID: apps[0].ID, Company: domain.CompanyRef{ID: aperture, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusSaved, CreatedAt: created.UTC()},
		{
			ID: apps[1].ID, Company: domain.CompanyRef{ID: blackMesa, Name: "Black Mesa"}, Role: "Platform Engineer", Status: domain.StatusApplied, AppliedAt: &later, Notes: "Some note", CreatedAt: later,
			Postings: []domain.Posting{{ID: 1, ApplicationID: new(apps[1].ID), URL: greenhouseURL, CreatedAt: later}},
		},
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
}

func TestCreateApplicationUnknownCompany(t *testing.T) {
	s := mustMigrate(t)

	_, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		CompanyID: 42,
		Role:      "DevOps Engineer",
		Status:    domain.StatusSaved,
	}, created)

	got, ok := errors.AsType[domain.FieldErrors](err)
	if !ok {
		t.Fatalf("CreateApplication error = %v, want FieldErrors", err)
	}
	if want := (domain.FieldErrors{"company_id": "unknown company"}); !maps.Equal(got, want) {
		t.Errorf("CreateApplication errors = %v, want %v", got, want)
	}
}

func TestCreateApplicationRollsBack(t *testing.T) {
	s := mustMigrate(t)

	// The second link is a duplicate, so it fails after the application is inserted
	link := "https://example.com/jobs/1"
	_, err := s.CreateApplication(t.Context(), domain.ApplicationInput{
		CompanyID:   mustCreateCompany(t, s, "Aperture", created),
		Role:        "DevOps Engineer",
		Status:      domain.StatusSaved,
		PostingURLs: []string{link, link},
	}, created)
	if err == nil {
		t.Fatal("CreateApplication with a duplicate link succeeded")
	}

	apps, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if len(apps) != 0 {
		t.Errorf("ListApplications = %+v, want none", apps)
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
		Notes:     new("Some note"),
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
	want.Notes = "Some note"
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

func TestApplicationReferrer(t *testing.T) {
	s := mustMigrate(t)
	jane := mustCreatePerson(t, s, domain.PersonInput{Name: "Jane Doe"})
	john := mustCreatePerson(t, s, domain.PersonInput{Name: "John Doe"})

	in := domain.ApplicationInput{
		CompanyID:  mustCreateCompany(t, s, "Aperture Science", created),
		Role:       "DevOps Engineer",
		Status:     domain.StatusSaved,
		ReferredBy: &jane.ID,
	}
	app, err := s.CreateApplication(t.Context(), in, created)
	if err != nil {
		t.Fatalf("CreateApplication: %v", err)
	}
	if want := (&domain.PersonRef{ID: jane.ID, Name: "Jane Doe"}); !reflect.DeepEqual(app.ReferredBy, want) {
		t.Errorf("created with referrer %+v, want %+v", app.ReferredBy, want)
	}

	in.ReferredBy = new(int64(42))
	_, createErr := s.CreateApplication(t.Context(), in, created)
	_, updateErr := s.UpdateApplication(t.Context(), app.ID, domain.ApplicationUpdate{ReferredBy: new(int64(42))}, created)
	for name, err := range map[string]error{"CreateApplication": createErr, "UpdateApplication": updateErr} {
		got, ok := errors.AsType[domain.FieldErrors](err)
		if !ok || !maps.Equal(got, domain.FieldErrors{"referred_by": "unknown person"}) {
			t.Errorf("%s error = %v, want referred_by: unknown person", name, err)
		}
	}

	// Each update starts from the result of the one before
	updates := []struct {
		name   string
		update domain.ApplicationUpdate
		want   *domain.PersonRef
	}{
		{"left out", domain.ApplicationUpdate{Role: new("SRE")}, &domain.PersonRef{ID: jane.ID, Name: "Jane Doe"}},
		{"changed", domain.ApplicationUpdate{ReferredBy: &john.ID}, &domain.PersonRef{ID: john.ID, Name: "John Doe"}},
		{"cleared", domain.ApplicationUpdate{ReferredBy: new(int64(0))}, nil},
	}

	for _, tt := range updates {
		got, err := s.UpdateApplication(t.Context(), app.ID, tt.update, created)
		if err != nil {
			t.Fatalf("%s: UpdateApplication: %v", tt.name, err)
		}
		if !reflect.DeepEqual(got.ReferredBy, tt.want) {
			t.Errorf("%s: referrer = %+v, want %+v", tt.name, got.ReferredBy, tt.want)
		}
	}
}

func TestDeleteApplication(t *testing.T) {
	s := mustMigrate(t)
	gone := mustCreateApplication(t, s, "Aperture Science")
	mustAddPosting(t, s, gone.ID, greenhouseURL, created)
	kept := mustCreateApplication(t, s, "Black Mesa")
	kept.Postings = []domain.Posting{mustAddPosting(t, s, kept.ID, greenhouseURL, created)}

	if err := s.DeleteApplication(t.Context(), gone.ID); err != nil {
		t.Fatalf("DeleteApplication: %v", err)
	}

	// The other application keeps its posting
	stored, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}
	if !reflect.DeepEqual(stored, []domain.Application{kept}) {
		t.Errorf("stored =\n%+v\nwant\n%+v", stored, []domain.Application{kept})
	}

	if err := s.DeleteApplication(t.Context(), gone.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("second DeleteApplication error = %v, want ErrNotFound", err)
	}
}
