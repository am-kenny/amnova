package httpapi_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

func (s *fakeStore) CreatePerson(ctx context.Context, in domain.PersonInput, now time.Time) (domain.Person, error) {
	p, err := s.personFromInput(ctx, 0, in)
	if err != nil {
		return domain.Person{}, err
	}

	p.ID = int64(len(s.people) + 1)
	p.CreatedAt = now
	s.people = append(s.people, p)
	return p, nil
}

func (s *fakeStore) ListPeople(context.Context) ([]domain.Person, error) {
	return s.people, nil
}

func (s *fakeStore) GetPerson(_ context.Context, id int64) (domain.Person, error) {
	i := slices.IndexFunc(s.people, func(p domain.Person) bool { return p.ID == id })
	if i < 0 {
		return domain.Person{}, domain.ErrNotFound
	}
	return s.people[i], nil
}

func (s *fakeStore) UpdatePerson(ctx context.Context, id int64, in domain.PersonInput, _ time.Time) (domain.Person, error) {
	i := slices.IndexFunc(s.people, func(p domain.Person) bool { return p.ID == id })
	if i < 0 {
		return domain.Person{}, domain.ErrNotFound
	}

	p, err := s.personFromInput(ctx, id, in)
	if err != nil {
		return domain.Person{}, err
	}

	p.ID = id
	p.CreatedAt = s.people[i].CreatedAt
	s.people[i] = p
	return p, nil
}

func (s *fakeStore) DeletePerson(_ context.Context, id int64) error {
	i := slices.IndexFunc(s.people, func(p domain.Person) bool { return p.ID == id })
	if i < 0 {
		return domain.ErrNotFound
	}
	if slices.ContainsFunc(s.apps, func(a domain.Application) bool { return a.ReferredBy != nil && a.ReferredBy.ID == id }) {
		return domain.ErrPersonInUse
	}

	s.people = slices.Delete(s.people, i, i+1)
	return nil
}

// personFromInput checks the company and the unique fields like the database does and builds the person.
// skipID is the person being updated, whose own email and LinkedIn URL do not conflict.
func (s *fakeStore) personFromInput(ctx context.Context, skipID int64, in domain.PersonInput) (domain.Person, error) {
	p := domain.Person{
		Name:        in.Name,
		Email:       in.Email,
		Phone:       in.Phone,
		LinkedInURL: in.LinkedInURL,
		Notes:       in.Notes,
		IsReferrer:  in.IsReferrer,
	}

	if in.CompanyID != nil {
		c, err := s.GetCompany(ctx, *in.CompanyID)
		if err != nil {
			return domain.Person{}, domain.FieldErrors{"company_id": "unknown company"}
		}
		p.Company = &domain.CompanyRef{ID: c.ID, Name: c.Name}
	}

	if slices.ContainsFunc(s.people, func(other domain.Person) bool {
		return other.ID != skipID &&
			((in.Email != "" && other.Email == in.Email) || (in.LinkedInURL != "" && other.LinkedInURL == in.LinkedInURL))
	}) {
		return domain.Person{}, domain.ErrPersonExists
	}

	return p, nil
}

func TestCreatePerson(t *testing.T) {
	store := &fakeStore{companies: []domain.Company{{ID: 1, Name: "Aperture Science", CreatedAt: now}}}

	rec := do(t, store, http.MethodPost, "/api/v1/people", `{
		"name": " Jane Doe ",
		"company_id": 1,
		"email": "Jane.Doe@Example.com",
		"phone": "+49 30 1234567",
		"linkedin_url": "https://www.LinkedIn.com/in/Jane-Doe",
		"notes": "Met at a meetup",
		"is_referrer": true
	}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body)
	}

	var got oapi.Person
	decode(t, rec, "application/json", &got)

	// Validated before it is stored: name trimmed, email in lower case
	want := oapi.Person{
		Id:          1,
		Name:        "Jane Doe",
		Company:     &oapi.CompanyRef{Id: 1, Name: "Aperture Science"},
		Email:       new("jane.doe@example.com"),
		Phone:       new("+49 30 1234567"),
		LinkedinUrl: new("https://www.linkedin.com/in/jane-doe"),
		Notes:       new("Met at a meetup"),
		IsReferrer:  true,
		CreatedAt:   now,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body =\n%+v\nwant\n%+v", got, want)
	}
}

func TestUpdatePerson(t *testing.T) {
	store := &fakeStore{people: []domain.Person{{ID: 1, Name: "Jane Doe", Email: "jane.doe@example.com", CreatedAt: now.Add(-time.Hour)}}}

	// Fields left out are cleared
	rec := do(t, store, http.MethodPut, "/api/v1/people/1", `{"name":" Jane Smith ","is_referrer":true}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}

	var got oapi.Person
	decode(t, rec, "application/json", &got)

	want := oapi.Person{Id: 1, Name: "Jane Smith", IsReferrer: true, CreatedAt: now.Add(-time.Hour)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}

func TestPersonErrors(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		wantCode   string
	}{
		{"create with invalid fields", http.MethodPost, "/api/v1/people", `{"name":" ","linkedin_url":"https://github.com/jane"}`, http.StatusUnprocessableEntity, "validation_failed"},
		{"create at an unknown company", http.MethodPost, "/api/v1/people", `{"name":"Jane Doe","company_id":42}`, http.StatusUnprocessableEntity, "validation_failed"},
		{"create with the email of another person", http.MethodPost, "/api/v1/people", `{"name":"Jane D.","email":"john.doe@example.com"}`, http.StatusConflict, "person_exists"},
		{"update with a blank name", http.MethodPut, "/api/v1/people/1", `{"name":" "}`, http.StatusUnprocessableEntity, "validation_failed"},
		{"update with the email of another person", http.MethodPut, "/api/v1/people/1", `{"name":"Jane Doe","email":"john.doe@example.com"}`, http.StatusConflict, "person_exists"},
		{"get an unknown person", http.MethodGet, "/api/v1/people/42", "", http.StatusNotFound, "not_found"},
		{"update an unknown person", http.MethodPut, "/api/v1/people/42", `{"name":"Jane Doe"}`, http.StatusNotFound, "not_found"},
		{"delete an unknown person", http.MethodDelete, "/api/v1/people/42", "", http.StatusNotFound, "not_found"},
		{"delete a person who referred an application", http.MethodDelete, "/api/v1/people/1", "", http.StatusConflict, "person_in_use"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{
				people: []domain.Person{
					{ID: 1, Name: "Jane Doe", CreatedAt: now},
					{ID: 2, Name: "John Doe", Email: "john.doe@example.com", CreatedAt: now},
				},
				apps: []domain.Application{{ID: 1, ReferredBy: &domain.PersonRef{ID: 1, Name: "Jane Doe"}}},
			}

			rec := do(t, store, tt.method, tt.path, tt.body)

			wantProblem(t, rec, tt.wantStatus, tt.wantCode)
		})
	}
}

func TestListPeople(t *testing.T) {
	tests := []struct {
		name   string
		people []domain.Person
		want   []oapi.Person
	}{
		// An empty list, not null
		{"no people", nil, []oapi.Person{}},
		{
			"people",
			[]domain.Person{
				{ID: 1, Name: "Jane Doe", Company: &domain.CompanyRef{ID: 1, Name: "Aperture Science"}, IsReferrer: true, CreatedAt: now},
				{ID: 2, Name: "John Doe", CreatedAt: now},
			},
			[]oapi.Person{
				{Id: 1, Name: "Jane Doe", Company: &oapi.CompanyRef{Id: 1, Name: "Aperture Science"}, IsReferrer: true, CreatedAt: now},
				{Id: 2, Name: "John Doe", CreatedAt: now},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, &fakeStore{people: tt.people}, http.MethodGet, "/api/v1/people", "")

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
			}

			var got []oapi.Person
			decode(t, rec, "application/json", &got)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("body =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestDeletePerson(t *testing.T) {
	store := &fakeStore{people: []domain.Person{{ID: 1, Name: "Jane Doe", CreatedAt: now}}}

	rec := do(t, store, http.MethodDelete, "/api/v1/people/1", "")

	if rec.Code != http.StatusNoContent || len(store.people) != 0 {
		t.Errorf("status = %d, %d people left; want %d, none", rec.Code, len(store.people), http.StatusNoContent)
	}
}
