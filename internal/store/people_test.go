package store

import (
	"errors"
	"maps"
	"reflect"
	"testing"

	"github.com/am-kenny/amnova/internal/domain"
)

// mustCreatePerson stores a person and returns it
func mustCreatePerson(t *testing.T, s *Store, in domain.PersonInput) domain.Person {
	t.Helper()

	p, err := s.CreatePerson(t.Context(), in, created)
	if err != nil {
		t.Fatalf("CreatePerson(%s): %v", in.Name, err)
	}

	return p
}

func TestCreatePerson(t *testing.T) {
	s := mustMigrate(t)
	aperture := mustCreateCompany(t, s, "Aperture Science", created)

	got := mustCreatePerson(t, s, domain.PersonInput{
		Name:        "Jane Doe",
		CompanyID:   &aperture,
		Email:       "jane.doe@example.com",
		Phone:       "+49 30 1234567",
		LinkedInURL: "https://www.linkedin.com/in/jane-doe",
		Notes:       "Met at a meetup",
		IsReferrer:  true,
	})

	// Returned with the company name, the time back in UTC
	want := domain.Person{
		ID:          got.ID,
		Name:        "Jane Doe",
		Company:     &domain.CompanyRef{ID: aperture, Name: "Aperture Science"},
		Email:       "jane.doe@example.com",
		Phone:       "+49 30 1234567",
		LinkedInURL: "https://www.linkedin.com/in/jane-doe",
		Notes:       "Met at a meetup",
		IsReferrer:  true,
		CreatedAt:   created.UTC(),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CreatePerson =\n%+v\nwant\n%+v", got, want)
	}

	// Empty fields are stored as NULL, so two people without an email or LinkedIn URL do not clash
	mustCreatePerson(t, s, domain.PersonInput{Name: "John Doe"})
	mustCreatePerson(t, s, domain.PersonInput{Name: "Max Mustermann"})
}

func TestCreatePersonUnknownCompany(t *testing.T) {
	s := mustMigrate(t)

	_, err := s.CreatePerson(t.Context(), domain.PersonInput{Name: "Jane Doe", CompanyID: new(int64(42))}, created)

	got, ok := errors.AsType[domain.FieldErrors](err)
	if !ok || !maps.Equal(got, domain.FieldErrors{"company_id": "unknown company"}) {
		t.Errorf("CreatePerson error = %v, want company_id: unknown company", err)
	}
}

func TestCreatePersonDuplicate(t *testing.T) {
	s := mustMigrate(t)
	mustCreatePerson(t, s, domain.PersonInput{
		Name:        "Jane Doe",
		Email:       "jane.doe@example.com",
		LinkedInURL: "https://www.linkedin.com/in/jane-doe",
	})

	tests := []struct {
		name string
		in   domain.PersonInput
	}{
		{"email", domain.PersonInput{Name: "Jane D.", Email: "jane.doe@example.com"}},
		{"LinkedIn URL", domain.PersonInput{Name: "Jane D.", LinkedInURL: "https://www.linkedin.com/in/jane-doe"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.CreatePerson(t.Context(), tt.in, created)
			if !errors.Is(err, domain.ErrPersonExists) {
				t.Errorf("CreatePerson error = %v, want ErrPersonExists", err)
			}
		})
	}
}

func TestListPeople(t *testing.T) {
	s := mustMigrate(t)
	aperture := mustCreateCompany(t, s, "Aperture Science", created)

	john := mustCreatePerson(t, s, domain.PersonInput{Name: "John Doe"})
	jane := mustCreatePerson(t, s, domain.PersonInput{Name: "jane Doe", CompanyID: &aperture})
	mustermann := mustCreatePerson(t, s, domain.PersonInput{Name: "Max Mustermann"})

	got, err := s.ListPeople(t.Context())
	if err != nil {
		t.Fatalf("ListPeople: %v", err)
	}

	want := []domain.Person{jane, john, mustermann}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListPeople =\n%+v\nwant\n%+v", got, want)
	}
}

func TestUpdatePerson(t *testing.T) {
	s := mustMigrate(t)
	aperture := mustCreateCompany(t, s, "Aperture Science", created)
	blackMesa := mustCreateCompany(t, s, "Black Mesa", created)
	p := mustCreatePerson(t, s, domain.PersonInput{
		Name:        "Jane Doe",
		CompanyID:   &aperture,
		Email:       "jane.doe@example.com",
		LinkedInURL: "https://www.linkedin.com/in/jane-doe",
	})

	// Keeping her own email is no conflict, and fields left out of the input are cleared
	got, err := s.UpdatePerson(t.Context(), p.ID, domain.PersonInput{
		Name:       "Jane Smith",
		CompanyID:  &blackMesa,
		Email:      "jane.doe@example.com",
		Phone:      "+49 30 1234567",
		IsReferrer: true,
	}, created)
	if err != nil {
		t.Fatalf("UpdatePerson: %v", err)
	}

	want := domain.Person{
		ID:         p.ID,
		Name:       "Jane Smith",
		Company:    &domain.CompanyRef{ID: blackMesa, Name: "Black Mesa"},
		Email:      "jane.doe@example.com",
		Phone:      "+49 30 1234567",
		IsReferrer: true,
		CreatedAt:  created.UTC(),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("UpdatePerson =\n%+v\nwant\n%+v", got, want)
	}
}

func TestDeletePerson(t *testing.T) {
	s := mustMigrate(t)
	p := mustCreatePerson(t, s, domain.PersonInput{Name: "Jane Doe"})

	if err := s.DeletePerson(t.Context(), p.ID); err != nil {
		t.Fatalf("DeletePerson: %v", err)
	}

	_, err := s.GetPerson(t.Context(), p.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetPerson after delete error = %v, want ErrNotFound", err)
	}
}

func TestDeletePersonInUse(t *testing.T) {
	s := mustMigrate(t)
	p := mustCreatePerson(t, s, domain.PersonInput{Name: "Jane Doe"})
	app := mustCreateApplication(t, s, "Aperture Science")

	if _, err := s.UpdateApplication(t.Context(), app.ID, domain.ApplicationUpdate{ReferredBy: &p.ID}, created); err != nil {
		t.Fatalf("UpdateApplication: %v", err)
	}

	if err := s.DeletePerson(t.Context(), p.ID); !errors.Is(err, domain.ErrPersonInUse) {
		t.Errorf("DeletePerson error = %v, want ErrPersonInUse", err)
	}
}

func TestPersonNotFound(t *testing.T) {
	s := mustMigrate(t)

	_, getErr := s.GetPerson(t.Context(), 42)
	_, updateErr := s.UpdatePerson(t.Context(), 42, domain.PersonInput{Name: "Jane Doe"}, created)
	deleteErr := s.DeletePerson(t.Context(), 42)

	for name, err := range map[string]error{"GetPerson": getErr, "UpdatePerson": updateErr, "DeletePerson": deleteErr} {
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s error = %v, want ErrNotFound", name, err)
		}
	}
}

func TestDeleteCompanyKeepsPeople(t *testing.T) {
	s := mustMigrate(t)
	aperture := mustCreateCompany(t, s, "Aperture Science", created)
	p := mustCreatePerson(t, s, domain.PersonInput{Name: "Jane Doe", CompanyID: &aperture})

	if err := s.DeleteCompany(t.Context(), aperture); err != nil {
		t.Fatalf("DeleteCompany: %v", err)
	}

	got, err := s.GetPerson(t.Context(), p.ID)
	if err != nil {
		t.Fatalf("GetPerson: %v", err)
	}
	if got.Company != nil {
		t.Errorf("company = %+v, want none", got.Company)
	}
}
