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

// CreatePerson stores a validated person and returns it.
// Returns domain.FieldErrors for a company that does not exist
// and domain.ErrPersonExists if another person has the email or LinkedIn URL.
func (s *Store) CreatePerson(ctx context.Context, in domain.PersonInput, now time.Time) (domain.Person, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Person{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)
	stamp := formatTime(now)

	id, err := q.InsertPerson(ctx, sqlc.InsertPersonParams{
		Name:        in.Name,
		CompanyID:   nullIDPtr(in.CompanyID),
		Email:       nullString(in.Email),
		Phone:       nullString(in.Phone),
		LinkedinUrl: nullString(in.LinkedInURL),
		Notes:       nullString(in.Notes),
		IsReferrer:  in.IsReferrer,
		CreatedAt:   stamp,
		UpdatedAt:   stamp,
	})
	if err != nil {
		return domain.Person{}, personWriteError("insert person", err)
	}

	// Read it back for the company name
	p, err := getPerson(ctx, q, id)
	if err != nil {
		return domain.Person{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Person{}, fmt.Errorf("commit: %w", err)
	}

	return p, nil
}

// ListPeople returns every person, sorted by name.
func (s *Store) ListPeople(ctx context.Context) ([]domain.Person, error) {
	rows, err := sqlc.New(s.db).ListPeople(ctx)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}

	people := make([]domain.Person, 0, len(rows))
	for _, r := range rows {
		p, err := toPerson(r.Person, r.CompanyName)
		if err != nil {
			return nil, err
		}
		people = append(people, p)
	}

	return people, nil
}

// GetPerson returns the person with the id.
// Returns domain.ErrNotFound for an unknown id.
func (s *Store) GetPerson(ctx context.Context, id int64) (domain.Person, error) {
	return getPerson(ctx, sqlc.New(s.db), id)
}

// UpdatePerson replaces every field of the person with a validated input and returns it.
// Returns domain.ErrNotFound for an unknown id, domain.FieldErrors for a company that does not exist
// and domain.ErrPersonExists if another person has the email or LinkedIn URL.
func (s *Store) UpdatePerson(ctx context.Context, id int64, in domain.PersonInput, now time.Time) (domain.Person, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Person{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := sqlc.New(tx)

	n, err := q.UpdatePerson(ctx, sqlc.UpdatePersonParams{
		Name:        in.Name,
		CompanyID:   nullIDPtr(in.CompanyID),
		Email:       nullString(in.Email),
		Phone:       nullString(in.Phone),
		LinkedinUrl: nullString(in.LinkedInURL),
		Notes:       nullString(in.Notes),
		IsReferrer:  in.IsReferrer,
		UpdatedAt:   formatTime(now),
		ID:          id,
	})
	if err != nil {
		return domain.Person{}, personWriteError("update person", err)
	}
	if n == 0 {
		return domain.Person{}, domain.ErrNotFound
	}

	p, err := getPerson(ctx, q, id)
	if err != nil {
		return domain.Person{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Person{}, fmt.Errorf("commit: %w", err)
	}

	return p, nil
}

// DeletePerson deletes the person with the id.
// Returns domain.ErrNotFound for an unknown id
// and domain.ErrPersonInUse if the person referred an application.
func (s *Store) DeletePerson(ctx context.Context, id int64) error {
	n, err := sqlc.New(s.db).DeletePerson(ctx, id)
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.ErrPersonInUse
	}
	if err != nil {
		return fmt.Errorf("delete person: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// getPerson reads one person with the company name.
// Returns domain.ErrNotFound for an unknown id.
func getPerson(ctx context.Context, q *sqlc.Queries, id int64) (domain.Person, error) {
	r, err := q.GetPerson(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Person{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Person{}, fmt.Errorf("get person: %w", err)
	}

	return toPerson(r.Person, r.CompanyName)
}

// personWriteError turns a constraint violation into a domain error
// and wraps any other error with the operation.
func personWriteError(op string, err error) error {
	switch {
	case isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY):
		return domain.FieldErrors{"company_id": "unknown company"}
	case isConstraint(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE):
		return domain.ErrPersonExists
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}

// toPerson builds a domain person from a stored row and the name of its company.
func toPerson(r sqlc.Person, companyName sql.NullString) (domain.Person, error) {
	created, err := parseTime(r.CreatedAt)
	if err != nil {
		return domain.Person{}, fmt.Errorf("person %d created at: %w", r.ID, err)
	}

	p := domain.Person{
		ID:          r.ID,
		Name:        r.Name,
		Email:       r.Email.String,
		Phone:       r.Phone.String,
		LinkedInURL: r.LinkedinUrl.String,
		Notes:       r.Notes.String,
		IsReferrer:  r.IsReferrer,
		CreatedAt:   created,
	}
	if r.CompanyID.Valid {
		p.Company = &domain.CompanyRef{ID: r.CompanyID.Int64, Name: companyName.String}
	}

	return p, nil
}

// nullIDPtr returns id as a nullable database id.
func nullIDPtr(id *int64) sql.NullInt64 {
	if id == nil {
		return sql.NullInt64{}
	}

	return nullID(*id)
}

// nullString returns s as a nullable database text.
func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}
