package store

import (
	"errors"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/store/sqlc"
)

const (
	greenhouseURL = "https://job-boards.greenhouse.io/aperture/jobs/4012345"
	linkedinURL   = "https://www.linkedin.com/jobs/view/3912345678"
)

// mustAddPosting stores a posting for an application and returns it
func mustAddPosting(t *testing.T, s *Store, applicationID int64, url string, now time.Time) domain.Posting {
	t.Helper()
	p, err := s.CreatePosting(t.Context(), domain.PostingInput{ApplicationID: applicationID, URL: url}, now)
	if err != nil {
		t.Fatalf("AddPosting(%s): %v", url, err)
	}
	return p
}

// mustListPostings returns the postings of each application, keyed by application id
func mustListPostings(t *testing.T, s *Store) map[int64][]domain.Posting {
	t.Helper()
	apps, err := s.ListApplications(t.Context())
	if err != nil {
		t.Fatalf("ListApplications: %v", err)
	}

	postings := make(map[int64][]domain.Posting, len(apps))
	for _, app := range apps {
		postings[app.ID] = app.Postings
	}
	return postings
}

func TestAddPosting(t *testing.T) {
	s := mustMigrate(t)
	app := mustCreateApplication(t, s, "Aperture Science")
	other := mustCreateApplication(t, s, "Black Mesa")
	later := created.Add(time.Hour)

	first := mustAddPosting(t, s, app.ID, greenhouseURL, created)
	second := mustAddPosting(t, s, app.ID, linkedinURL, later)
	// Another application may have the same URL, for example after a repost
	repost := mustAddPosting(t, s, other.ID, greenhouseURL, later)

	// Listed with their application in the order they were added, times in UTC
	want := map[int64][]domain.Posting{
		app.ID: {
			{ID: first.ID, ApplicationID: &app.ID, URL: greenhouseURL, CreatedAt: created.UTC()},
			{ID: second.ID, ApplicationID: &app.ID, URL: linkedinURL, CreatedAt: later.UTC()},
		},
		other.ID: {{ID: repost.ID, ApplicationID: &other.ID, URL: greenhouseURL, CreatedAt: later.UTC()}},
	}
	if got := mustListPostings(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("listed postings =\n%+v\nwant\n%+v", got, want)
	}

	// Reading one application, as create and update do, brings the same postings
	got, err := getApplication(t.Context(), sqlc.New(s.db), app.ID)
	if err != nil {
		t.Fatalf("getApplication: %v", err)
	}
	if !reflect.DeepEqual(got.Postings, want[app.ID]) {
		t.Errorf("postings of one application =\n%+v\nwant\n%+v", got.Postings, want[app.ID])
	}
}

func TestAddPostingErrors(t *testing.T) {
	s := mustMigrate(t)
	app := mustCreateApplication(t, s, "Aperture Science")
	mustAddPosting(t, s, app.ID, greenhouseURL, created)

	_, err := s.CreatePosting(t.Context(), domain.PostingInput{ApplicationID: app.ID, URL: greenhouseURL}, created)
	if !errors.Is(err, domain.ErrPostingExists) {
		t.Errorf("AddPosting with the same URL error = %v, want ErrPostingExists", err)
	}

	_, err = s.CreatePosting(t.Context(), domain.PostingInput{ApplicationID: 42, URL: greenhouseURL}, created)
	got, ok := errors.AsType[domain.FieldErrors](err)
	if want := (domain.FieldErrors{"application_id": "unknown application"}); !ok || !maps.Equal(got, want) {
		t.Errorf("AddPosting for an unknown application error = %v, want %v", err, want)
	}
}

func TestDeletePosting(t *testing.T) {
	s := mustMigrate(t)
	app := mustCreateApplication(t, s, "Aperture Science")
	kept := mustAddPosting(t, s, app.ID, greenhouseURL, created)
	gone := mustAddPosting(t, s, app.ID, linkedinURL, created)

	if err := s.DeletePosting(t.Context(), gone.ID); err != nil {
		t.Fatalf("DeletePosting: %v", err)
	}

	if got := mustListPostings(t, s)[app.ID]; !reflect.DeepEqual(got, []domain.Posting{kept}) {
		t.Errorf("postings after delete =\n%+v\nwant\n%+v", got, []domain.Posting{kept})
	}

	if err := s.DeletePosting(t.Context(), gone.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("second DeletePosting error = %v, want ErrNotFound", err)
	}
}
