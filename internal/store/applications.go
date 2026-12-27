package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sqlite3 "modernc.org/sqlite/lib"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/store/sqlc"
)

// CreateApplication stores a validated application with its postings and returns it.
// Returns domain.FieldErrors for a company or referrer that does not exist.
func (s *Store) CreateApplication(ctx context.Context, in domain.ApplicationInput, now time.Time) (domain.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Application{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)
	stamp := formatTime(now)

	if in.ReferredBy != nil {
		if err := checkReferrer(ctx, q, *in.ReferredBy); err != nil {
			return domain.Application{}, err
		}
	}

	r, err := q.InsertApplication(ctx, sqlc.InsertApplicationParams{
		CompanyID:  in.CompanyID,
		Role:       in.Role,
		Status:     string(in.Status),
		AppliedAt:  nullTime(in.AppliedAt),
		ReferredBy: nullIDPtr(in.ReferredBy),
		Notes:      nullString(in.Notes),
		CreatedAt:  stamp,
		UpdatedAt:  stamp,
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.Application{}, domain.FieldErrors{"company_id": "unknown company"}
	}
	if err != nil {
		return domain.Application{}, fmt.Errorf("insert application: %w", err)
	}

	for _, link := range in.PostingURLs {
		_, err := q.InsertPosting(ctx, sqlc.InsertPostingParams{
			ApplicationID: nullID(r.ID),
			Url:           link,
			CreatedAt:     stamp,
		})
		if err != nil {
			return domain.Application{}, fmt.Errorf("insert posting: %w", err)
		}
	}

	// Read it back for the names and the postings
	app, err := getApplication(ctx, q, r.ID)
	if err != nil {
		return domain.Application{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Application{}, fmt.Errorf("commit: %w", err)
	}

	return app, nil
}

// ListApplications returns all applications with related postings, newest first.
func (s *Store) ListApplications(ctx context.Context) ([]domain.Application, error) {
	q := sqlc.New(s.db)

	rows, err := q.ListApplications(ctx)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}

	postings, err := postingsByApplication(ctx, q)
	if err != nil {
		return nil, err
	}

	apps := make([]domain.Application, 0, len(rows))
	for _, r := range rows {
		app, err := toApplication(sqlc.GetApplicationRow(r))
		if err != nil {
			return nil, err
		}
		app.Postings = postings[app.ID]
		apps = append(apps, app)
	}

	return apps, nil
}

// UpdateApplication applies u to an application and returns the stored result.
// Returns domain.ErrNotFound for an unknown id.
// Returns domain.FieldErrors for invalid fields.
func (s *Store) UpdateApplication(ctx context.Context, id int64, u domain.ApplicationUpdate, now time.Time) (domain.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Application{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)

	app, err := getApplication(ctx, q, id)
	if err != nil {
		return domain.Application{}, err
	}

	if err := app.Update(u, now); err != nil {
		return domain.Application{}, err
	}

	var referredBy *int64
	if app.ReferredBy != nil {
		referredBy = &app.ReferredBy.ID
		if err := checkReferrer(ctx, q, *referredBy); err != nil {
			return domain.Application{}, err
		}
	}

	err = q.UpdateApplication(ctx, sqlc.UpdateApplicationParams{
		CompanyID:  app.Company.ID,
		Role:       app.Role,
		Status:     string(app.Status),
		AppliedAt:  nullTime(app.AppliedAt),
		ReferredBy: nullIDPtr(referredBy),
		Notes:      nullString(app.Notes),
		UpdatedAt:  formatTime(now),
		ID:         app.ID,
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.Application{}, domain.FieldErrors{"company_id": "unknown company"}
	}
	if err != nil {
		return domain.Application{}, fmt.Errorf("update application: %w", err)
	}

	// Read it back for the name of a new company or referrer
	app, err = getApplication(ctx, q, id)
	if err != nil {
		return domain.Application{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Application{}, fmt.Errorf("commit: %w", err)
	}

	return app, nil
}

// DeleteApplication deletes the application by id and all relevant postings.
// Returns domain.ErrNotFound for an unknown id.
func (s *Store) DeleteApplication(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)

	if err = q.DeletePostingsByApplication(ctx, nullID(id)); err != nil {
		return fmt.Errorf("delete postings: %w", err)
	}

	n, err := q.DeleteApplication(ctx, id)
	if err != nil {
		return fmt.Errorf("delete application: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// getApplication reads one application with related postings.
// Returns domain.ErrNotFound for an unknown id.
func getApplication(ctx context.Context, q *sqlc.Queries, id int64) (domain.Application, error) {
	r, err := q.GetApplication(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Application{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Application{}, fmt.Errorf("get application: %w", err)
	}

	app, err := toApplication(r)
	if err != nil {
		return domain.Application{}, err
	}

	app.Postings, err = listApplicationPostings(ctx, q, id)
	if err != nil {
		return domain.Application{}, err
	}

	return app, nil
}

// checkReferrer returns domain.FieldErrors if the person does not exist.
func checkReferrer(ctx context.Context, q *sqlc.Queries, id int64) error {
	_, err := getPerson(ctx, q, id)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.FieldErrors{"referred_by": "unknown person"}
	}

	return err
}

// toApplication builds a domain application from a stored row.
func toApplication(r sqlc.GetApplicationRow) (domain.Application, error) {
	created, err := parseTime(r.CreatedAt)
	if err != nil {
		return domain.Application{}, fmt.Errorf("application %d created at: %w", r.ID, err)
	}

	applied, err := parseNullTime(r.AppliedAt)
	if err != nil {
		return domain.Application{}, fmt.Errorf("application %d applied at: %w", r.ID, err)
	}

	app := domain.Application{
		ID:        r.ID,
		Company:   domain.CompanyRef{ID: r.CompanyID, Name: r.CompanyName},
		Role:      r.Role,
		Status:    domain.Status(r.Status),
		AppliedAt: applied,
		Notes:     r.Notes.String,
		CreatedAt: created,
	}
	if r.ReferredBy.Valid {
		app.ReferredBy = &domain.PersonRef{ID: r.ReferredBy.Int64, Name: r.ReferredByName.String}
	}

	return app, nil
}

// formatTime returns t as RFC 3339 in UTC.
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// nullTime returns t as a nullable database time.
func nullTime(t *time.Time) sql.NullString {
	if t == nil {
		return sql.NullString{}
	}

	return sql.NullString{String: formatTime(*t), Valid: true}
}

// parseTime reads a time stored by formatTime.
func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}

// parseNullTime reads a nullable time stored by nullTime.
func parseNullTime(s sql.NullString) (*time.Time, error) {
	if !s.Valid {
		return nil, nil
	}

	t, err := parseTime(s.String)
	if err != nil {
		return nil, err
	}

	return &t, nil
}
