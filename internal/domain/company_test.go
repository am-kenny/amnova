package domain_test

import (
	"errors"
	"maps"
	"testing"

	"github.com/am-kenny/amnova/internal/domain"
)

func TestValidateCompany(t *testing.T) {
	got, err := domain.CompanyInput{Name: "  Aperture Science\t"}.Validate()
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}

	if got.Name != "Aperture Science" {
		t.Errorf("name = %q, want it trimmed", got.Name)
	}
}

func TestValidateCompanyErrors(t *testing.T) {
	tests := []struct {
		name string
		in   domain.CompanyInput
	}{
		{"missing", domain.CompanyInput{}},
		{"blank", domain.CompanyInput{Name: " \t\n"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.in.Validate()

			var got domain.FieldErrors
			if !errors.As(err, &got) {
				t.Fatalf("Validate error = %v, want FieldErrors", err)
			}
			want := domain.FieldErrors{"name": "required"}
			if !maps.Equal(got, want) {
				t.Errorf("Validate errors = %v, want %v", got, want)
			}
		})
	}
}

func TestCompanyUpdate(t *testing.T) {
	tests := []struct {
		name     string
		update   domain.CompanyUpdate
		wantName string
	}{
		{"rename trims the name", domain.CompanyUpdate{Name: new(" Black Mesa ")}, "Black Mesa"},
		{"no fields keeps the company", domain.CompanyUpdate{}, "Aperture Science"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := domain.Company{ID: 1, Name: "Aperture Science", CreatedAt: now}

			if err := c.Update(tt.update); err != nil {
				t.Fatalf("Update: %v", err)
			}

			want := domain.Company{ID: 1, Name: tt.wantName, CreatedAt: now}
			if c != want {
				t.Errorf("company = %+v, want %+v", c, want)
			}
		})
	}
}

func TestCompanyUpdateInvalid(t *testing.T) {
	c := domain.Company{ID: 1, Name: "Aperture Science", CreatedAt: now}
	before := c

	err := c.Update(domain.CompanyUpdate{Name: new("  ")})

	var got domain.FieldErrors
	if !errors.As(err, &got) {
		t.Fatalf("Update error = %v, want FieldErrors", err)
	}
	want := domain.FieldErrors{"name": "required"}
	if !maps.Equal(got, want) {
		t.Errorf("Update errors = %v, want %v", got, want)
	}
	if c != before {
		t.Errorf("company = %+v, want it unchanged %+v", c, before)
	}
}
