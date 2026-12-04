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

// CreateApplication stores a validated application, creating its company
// if needed. Returns the stored application.
func (s *Store) CreateApplication(ctx context.Context, in domain.ApplicationInput, now time.Time) (domain.Application, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Application{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)
	stamp := formatTime(now)

	companyID, err := q.UpsertCompany(ctx, sqlc.UpsertCompanyParams{
		Name:      in.Company,
		CreatedAt: stamp,
		UpdatedAt: stamp,
	})
	if err != nil {
		return domain.Application{}, fmt.Errorf("upsert company: %w", err)
	}

	r, err := q.InsertApplication(ctx, sqlc.InsertApplicationParams{
		CompanyID: companyID,
		Role:      in.Role,
		Status:    string(in.Status),
		AppliedAt: nullTime(in.AppliedAt),
		CreatedAt: stamp,
		UpdatedAt: stamp,
	})
	if err != nil {
		return domain.Application{}, fmt.Errorf("insert application: %w", err)
	}

	// Read it back, since an existing company keeps its stored spelling
	app, err := getApplication(ctx, q, r.ID)
	if err != nil {
		return domain.Application{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Application{}, fmt.Errorf("commit: %w", err)
	}

	return app, nil
}

// ListApplications returns all applications, newest first.
func (s *Store) ListApplications(ctx context.Context) ([]domain.Application, error) {
	rows, err := sqlc.New(s.db).ListApplications(ctx)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}

	apps := make([]domain.Application, 0, len(rows))
	for _, r := range rows {
		app, err := toApplication(r.ID, r.CompanyID, r.CompanyName, r.Role, r.Status, r.AppliedAt, r.CreatedAt)
		if err != nil {
			return nil, err
		}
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

	err = q.UpdateApplication(ctx, sqlc.UpdateApplicationParams{
		CompanyID: app.Company.ID,
		Role:      app.Role,
		Status:    string(app.Status),
		AppliedAt: nullTime(app.AppliedAt),
		UpdatedAt: formatTime(now),
		ID:        app.ID,
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.Application{}, domain.FieldErrors{"company_id": "unknown company"}
	}
	if err != nil {
		return domain.Application{}, fmt.Errorf("update application: %w", err)
	}

	// Read it back for the name of a new company
	app, err = getApplication(ctx, q, id)
	if err != nil {
		return domain.Application{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Application{}, fmt.Errorf("commit: %w", err)
	}

	return app, nil
}

// getApplication reads one application.
// Returns domain.ErrNotFound for an unknown id.
func getApplication(ctx context.Context, q *sqlc.Queries, id int64) (domain.Application, error) {
	r, err := q.GetApplication(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Application{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Application{}, fmt.Errorf("get application: %w", err)
	}

	return toApplication(r.ID, r.CompanyID, r.CompanyName, r.Role, r.Status, r.AppliedAt, r.CreatedAt)
}

// toApplication builds a domain application from stored columns.
func toApplication(id, companyID int64, company, role, status string, appliedAt sql.NullString, createdAt string) (domain.Application, error) {
	created, err := parseTime(createdAt)
	if err != nil {
		return domain.Application{}, fmt.Errorf("application %d created at: %w", id, err)
	}

	applied, err := parseNullTime(appliedAt)
	if err != nil {
		return domain.Application{}, fmt.Errorf("application %d applied at: %w", id, err)
	}

	return domain.Application{
		ID:        id,
		Company:   domain.CompanyRef{ID: companyID, Name: company},
		Role:      role,
		Status:    domain.Status(status),
		AppliedAt: applied,
		CreatedAt: created,
	}, nil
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
