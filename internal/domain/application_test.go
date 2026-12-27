package domain_test

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
)

// now is the fixed clock for these tests, 09:00 UTC given in Berlin time to check the UTC conversion
var now = time.Date(2026, 11, 25, 10, 0, 0, 0, time.FixedZone("CET", 60*60))

func TestValidateApplication(t *testing.T) {
	lastWeek := now.AddDate(0, 0, -7)

	tests := []struct {
		name          string
		in            domain.ApplicationInput
		wantAppliedAt string
	}{
		{"saved", domain.ApplicationInput{Status: domain.StatusSaved}, ""},
		{"applied now", domain.ApplicationInput{Status: domain.StatusApplied}, "2026-11-25T09:00:00Z"},
		{"applied last week", domain.ApplicationInput{Status: domain.StatusApplied, AppliedAt: &lastWeek}, "2026-11-18T09:00:00Z"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.in.CompanyID = 1
			tt.in.Role = "\tDevOps Engineer\n"
			tt.in.Notes = "\nSome note\n"
			tt.in.PostingURLs = []string{" https://jobs.example.com/1\n"}

			got, err := tt.in.Validate(now)
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}

			if got.CompanyID != 1 {
				t.Errorf("company id = %d, want 1", got.CompanyID)
			}
			if got.Role != "DevOps Engineer" {
				t.Errorf("role = %q, want it trimmed", got.Role)
			}
			if got.Notes != "Some note" {
				t.Errorf("notes = %q, want them trimmed", got.Notes)
			}
			if want := []string{"https://jobs.example.com/1"}; !slices.Equal(got.PostingURLs, want) {
				t.Errorf("posting urls = %q, want %q", got.PostingURLs, want)
			}

			var appliedAt string
			if got.AppliedAt != nil {
				appliedAt = got.AppliedAt.Format(time.RFC3339)
			}
			if appliedAt != tt.wantAppliedAt {
				t.Errorf("applied at = %q, want %q", appliedAt, tt.wantAppliedAt)
			}
		})
	}
}

func TestValidateApplicationErrors(t *testing.T) {
	tomorrow := now.AddDate(0, 0, 1)
	yesterday := now.AddDate(0, 0, -1)

	tests := []struct {
		name string
		in   domain.ApplicationInput
		want domain.FieldErrors
	}{
		{
			name: "everything missing",
			in:   domain.ApplicationInput{},
			want: domain.FieldErrors{"company_id": "required", "role": "required", "status": "must be saved or applied"},
		},
		{
			name: "blank role",
			in:   domain.ApplicationInput{CompanyID: 1, Role: "\t", Status: domain.StatusSaved},
			want: domain.FieldErrors{"role": "required"},
		},
		{
			name: "status a new application cannot start with",
			in:   domain.ApplicationInput{CompanyID: 1, Role: "DevOps Engineer", Status: domain.StatusOffer},
			want: domain.FieldErrors{"status": "must be saved or applied"},
		},
		{
			name: "applied in the future",
			in:   domain.ApplicationInput{CompanyID: 1, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &tomorrow},
			want: domain.FieldErrors{"applied_at": "cannot be in the future"},
		},
		{
			name: "saved with an applied date",
			in:   domain.ApplicationInput{CompanyID: 1, Role: "DevOps Engineer", Status: domain.StatusSaved, AppliedAt: &yesterday},
			want: domain.FieldErrors{"applied_at": "must be empty for a saved application"},
		},
		{
			name: "bad and duplicate posting urls",
			in: domain.ApplicationInput{CompanyID: 1, Role: "DevOps Engineer", Status: domain.StatusSaved, PostingURLs: []string{
				"https://jobs.example.com/1",
				"jobs.example.com/2",
				" https://jobs.example.com/1 ",
			}},
			want: domain.FieldErrors{"postings.1.url": "must be an http or https URL", "postings.2.url": "duplicate"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.in.Validate(now)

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

func TestApplicationUpdate(t *testing.T) {
	recorded := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	aperture := domain.CompanyRef{ID: 1, Name: "Aperture Science"}
	original := domain.Application{ID: 1, Company: aperture, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &recorded, Notes: "Some note"}

	tests := []struct {
		name   string
		update domain.ApplicationUpdate
		want   domain.Application
	}{
		{"nothing set", domain.ApplicationUpdate{}, original},
		{
			name:   "same company keeps its name",
			update: domain.ApplicationUpdate{CompanyID: new(int64(1))},
			want:   original,
		},
		{
			name:   "new company and trimmed role",
			update: domain.ApplicationUpdate{CompanyID: new(int64(2)), Role: new("\tSRE\n")},
			want:   domain.Application{ID: 1, Company: domain.CompanyRef{ID: 2}, Role: "SRE", Status: domain.StatusApplied, AppliedAt: &recorded, Notes: "Some note"},
		},
		{
			name:   "status follows the status rules",
			update: domain.ApplicationUpdate{Status: new(domain.StatusSaved)},
			want:   domain.Application{ID: 1, Company: aperture, Role: "DevOps Engineer", Status: domain.StatusSaved, Notes: "Some note"},
		},
		{
			name:   "trimmed notes",
			update: domain.ApplicationUpdate{Notes: new(" Some note\n")},
			want:   domain.Application{ID: 1, Company: aperture, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &recorded, Notes: "Some note"},
		},
		{
			name:   "empty notes clear them",
			update: domain.ApplicationUpdate{Notes: new("  ")},
			want:   domain.Application{ID: 1, Company: aperture, Role: "DevOps Engineer", Status: domain.StatusApplied, AppliedAt: &recorded},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := original
			if err := app.Update(tt.update, now); err != nil {
				t.Fatalf("Update: %v", err)
			}
			if !reflect.DeepEqual(app, tt.want) {
				t.Errorf("after Update = %+v, want %+v", app, tt.want)
			}
		})
	}
}

func TestApplicationUpdateErrors(t *testing.T) {
	tests := []struct {
		name   string
		update domain.ApplicationUpdate
		want   domain.FieldErrors
	}{
		{
			name:   "blank role",
			update: domain.ApplicationUpdate{Role: new("  ")},
			want:   domain.FieldErrors{"role": "required"},
		},
		{
			name:   "unknown status",
			update: domain.ApplicationUpdate{Status: new(domain.Status("unknown"))},
			want:   domain.FieldErrors{"status": "must be a valid status"},
		},
		{
			name:   "applied date in the future",
			update: domain.ApplicationUpdate{AppliedAt: new(now.Add(time.Second))},
			want:   domain.FieldErrors{"applied_at": "cannot be in the future"},
		},
		{
			name:   "applied date when moving back to saved",
			update: domain.ApplicationUpdate{Status: new(domain.StatusSaved), AppliedAt: new(now)},
			want:   domain.FieldErrors{"applied_at": "must be empty for a saved application"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := domain.Application{ID: 1, Company: domain.CompanyRef{ID: 1, Name: "Aperture Science"}, Role: "DevOps Engineer", Status: domain.StatusApplied}
			before := app

			err := app.Update(tt.update, now)

			got, ok := errors.AsType[domain.FieldErrors](err)
			if !ok {
				t.Fatalf("Update error = %v, want FieldErrors", err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("Update errors = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(app, before) {
				t.Errorf("application changed to %+v, want it unchanged", app)
			}
		})
	}
}

func TestApplicationUpdateSavedToAppliedWithDate(t *testing.T) {
	appliedAt := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	app := domain.Application{ID: 1, Status: domain.StatusSaved}

	if err := app.Update(domain.ApplicationUpdate{Status: new(domain.StatusApplied), AppliedAt: &appliedAt}, now); err != nil {
		t.Fatalf("Update: %v", err)
	}

	// The given date wins over the time ChangeStatus records
	if app.AppliedAt == nil || !app.AppliedAt.Equal(appliedAt) {
		t.Errorf("applied at = %v, want %v", app.AppliedAt, appliedAt)
	}
}

func TestApplicationChangeStatus(t *testing.T) {
	recorded := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		from          domain.Application
		to            domain.Status
		wantAppliedAt *time.Time
	}{
		{"leaving saved records now", domain.Application{Status: domain.StatusSaved}, domain.StatusApplied, new(now.UTC())},
		{"later status keeps the time", domain.Application{Status: domain.StatusApplied, AppliedAt: &recorded}, domain.StatusInterviewing, &recorded},
		{"back to saved clears the time", domain.Application{Status: domain.StatusApplied, AppliedAt: &recorded}, domain.StatusSaved, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := tt.from
			app.ChangeStatus(tt.to, now)

			if app.Status != tt.to {
				t.Errorf("status = %q, want %q", app.Status, tt.to)
			}
			if !reflect.DeepEqual(app.AppliedAt, tt.wantAppliedAt) {
				t.Errorf("applied at = %v, want %v", app.AppliedAt, tt.wantAppliedAt)
			}
		})
	}
}
