package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/store/sqlc"
)

// CreateCompany stores a validated company and returns it.
// Returns domain.ErrCompanyExists if the name is not unique.
func (s *Store) CreateCompany(ctx context.Context, in domain.CompanyInput, now time.Time) (domain.Company, error) {
	stamp := formatTime(now)

	r, err := sqlc.New(s.db).InsertCompany(ctx, sqlc.InsertCompanyParams{
		Name:      in.Name,
		CreatedAt: stamp,
		UpdatedAt: stamp,
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
		return domain.Company{}, domain.ErrCompanyExists
	}
	if err != nil {
		return domain.Company{}, fmt.Errorf("insert company: %w", err)
	}

	return toCompany(r)
}

// ListCompanies returns all companies sorted by name.
func (s *Store) ListCompanies(ctx context.Context) ([]domain.Company, error) {
	rows, err := sqlc.New(s.db).ListCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}

	companies := make([]domain.Company, 0, len(rows))
	for _, r := range rows {
		c, err := toCompany(r)
		if err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}

	return companies, nil
}

// GetCompany returns the company with the id.
// Returns domain.ErrNotFound for an unknown id.
func (s *Store) GetCompany(ctx context.Context, id int64) (domain.Company, error) {
	r, err := sqlc.New(s.db).GetCompany(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Company{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Company{}, fmt.Errorf("get company: %w", err)
	}

	return toCompany(r)
}

// UpdateCompany applies u to the company and returns it.
// Returns domain.ErrNotFound for an unknown id, domain.FieldErrors for invalid fields
// and domain.ErrCompanyExists if the new name is not unique.
func (s *Store) UpdateCompany(ctx context.Context, id int64, u domain.CompanyUpdate, now time.Time) (domain.Company, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Company{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)

	r, err := q.GetCompany(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Company{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Company{}, fmt.Errorf("get company: %w", err)
	}

	c, err := toCompany(r)
	if err != nil {
		return domain.Company{}, err
	}

	if err := c.Update(u); err != nil {
		return domain.Company{}, err
	}

	err = q.UpdateCompany(ctx, sqlc.UpdateCompanyParams{
		Name:      c.Name,
		UpdatedAt: formatTime(now),
		ID:        c.ID,
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
		return domain.Company{}, domain.ErrCompanyExists
	}
	if err != nil {
		return domain.Company{}, fmt.Errorf("update company: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return domain.Company{}, fmt.Errorf("commit: %w", err)
	}

	return c, nil
}

// DeleteCompany deletes the company with the id.
// Returns domain.ErrNotFound for an unknown id
// and domain.ErrCompanyInUse if applications still refer to it.
func (s *Store) DeleteCompany(ctx context.Context, id int64) error {
	n, err := sqlc.New(s.db).DeleteCompany(ctx, id)
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.ErrCompanyInUse
	}
	if err != nil {
		return fmt.Errorf("delete company: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// toCompany builds a domain company from a stored row.
func toCompany(r sqlc.Company) (domain.Company, error) {
	created, err := parseTime(r.CreatedAt)
	if err != nil {
		return domain.Company{}, fmt.Errorf("company %d created at: %w", r.ID, err)
	}

	return domain.Company{
		ID:        r.ID,
		Name:      r.Name,
		CreatedAt: created,
	}, nil
}

// isConstraint reports whether err is the SQLite constraint violation code.
func isConstraint(err error, code int) bool {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	return ok && sqliteErr.Code() == code
}
