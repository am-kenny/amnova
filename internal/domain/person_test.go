package domain_test

import (
	"errors"
	"maps"
	"reflect"
	"testing"

	"github.com/am-kenny/amnova/internal/domain"
)

func TestValidatePerson(t *testing.T) {
	tests := []struct {
		name string
		in   domain.PersonInput
		want domain.PersonInput
	}{
		{
			"every field",
			domain.PersonInput{
				Name:        "  Jane Doe\t",
				CompanyID:   new(int64(3)),
				Email:       " Jane.Doe@Example.com ",
				Phone:       " +49 30 1234567 ",
				LinkedInURL: " https://www.linkedin.com/in/jane-doe ",
				Notes:       "\nMet at a meetup\n",
				IsReferrer:  true,
			},
			domain.PersonInput{
				Name:        "Jane Doe",
				CompanyID:   new(int64(3)),
				Email:       "jane.doe@example.com",
				Phone:       "+49 30 1234567",
				LinkedInURL: "https://www.linkedin.com/in/jane-doe",
				Notes:       "Met at a meetup",
				IsReferrer:  true,
			},
		},
		{
			"LinkedIn country subdomain",
			domain.PersonInput{Name: "Jane Doe", LinkedInURL: "https://de.LinkedIn.com/in/jane-doe"},
			domain.PersonInput{Name: "Jane Doe", LinkedInURL: "https://de.LinkedIn.com/in/jane-doe"},
		},
		{
			// Blank fields stay empty, so they are stored as NULL and do not clash in the unique indexes
			"blank fields",
			domain.PersonInput{Name: "Jane Doe", Email: " ", LinkedInURL: "\t"},
			domain.PersonInput{Name: "Jane Doe"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.Validate()
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Validate =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestValidatePersonErrors(t *testing.T) {
	tests := []struct {
		name string
		in   domain.PersonInput
		want domain.FieldErrors
	}{
		{"blank name", domain.PersonInput{Name: " "}, domain.FieldErrors{"name": "required"}},
		{"invalid LinkedIn URL", domain.PersonInput{Name: "Jane", LinkedInURL: "linkedin.com/in/jane"}, domain.FieldErrors{"linkedin_url": "must be an http or https URL"}},
		{"another site", domain.PersonInput{Name: "Jane", LinkedInURL: "https://github.com/jane"}, domain.FieldErrors{"linkedin_url": "must be a LinkedIn URL"}},
		{"look-alike host", domain.PersonInput{Name: "Jane", LinkedInURL: "https://notlinkedin.com/in/jane"}, domain.FieldErrors{"linkedin_url": "must be a LinkedIn URL"}},
		{"every problem at once", domain.PersonInput{LinkedInURL: "nope"}, domain.FieldErrors{"name": "required", "linkedin_url": "must be an http or https URL"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.in.Validate()

			var got domain.FieldErrors
			if !errors.As(err, &got) {
				t.Fatalf("Validate error = %v, want FieldErrors", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("Validate errors = %v, want %v", got, tt.want)
			}
		})
	}
}
