package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	sqlite3 "modernc.org/sqlite/lib"

	"github.com/am-kenny/amnova/internal/domain"
	"github.com/am-kenny/amnova/internal/store/sqlc"
)

// CreatePosting stores a validated posting and returns it.
// Returns domain.FieldErrors for an application that does not exist
// and domain.ErrPostingExists if the application already has the URL.
func (s *Store) CreatePosting(ctx context.Context, in domain.PostingInput, now time.Time) (domain.Posting, error) {
	r, err := sqlc.New(s.db).InsertPosting(ctx, sqlc.InsertPostingParams{
		ApplicationID: nullID(in.ApplicationID),
		Url:           in.URL,
		CreatedAt:     formatTime(now),
	})
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY) {
		return domain.Posting{}, domain.FieldErrors{"application_id": "unknown application"}
	}
	if isConstraint(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
		return domain.Posting{}, domain.ErrPostingExists
	}
	if err != nil {
		return domain.Posting{}, fmt.Errorf("insert posting: %w", err)
	}

	return toPosting(r)
}

// DeletePosting deletes the posting with the id.
// Returns domain.ErrNotFound for an unknown id.
func (s *Store) DeletePosting(ctx context.Context, id int64) error {
	n, err := sqlc.New(s.db).DeletePosting(ctx, id)
	if err != nil {
		return fmt.Errorf("delete posting: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// listApplicationPostings reads the postings related to one application in the order they were added.
func listApplicationPostings(ctx context.Context, q *sqlc.Queries, applicationID int64) ([]domain.Posting, error) {
	rows, err := q.ListPostingsByApplication(ctx, nullID(applicationID))
	if err != nil {
		return nil, fmt.Errorf("list postings: %w", err)
	}

	var postings []domain.Posting
	for _, r := range rows {
		p, err := toPosting(r)
		if err != nil {
			return nil, err
		}
		postings = append(postings, p)
	}

	return postings, nil
}

// postingsByApplication reads every posting that is related to an application, keyed by application id.
func postingsByApplication(ctx context.Context, q *sqlc.Queries) (map[int64][]domain.Posting, error) {
	rows, err := q.ListPostings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list postings: %w", err)
	}

	byApp := make(map[int64][]domain.Posting)
	for _, r := range rows {
		p, err := toPosting(r)
		if err != nil {
			return nil, err
		}
		byApp[r.ApplicationID.Int64] = append(byApp[r.ApplicationID.Int64], p)
	}

	return byApp, nil
}

// toPosting builds a domain posting from a stored row.
func toPosting(r sqlc.Posting) (domain.Posting, error) {
	created, err := parseTime(r.CreatedAt)
	if err != nil {
		return domain.Posting{}, fmt.Errorf("posting %d created at: %w", r.ID, err)
	}

	p := domain.Posting{
		ID:        r.ID,
		URL:       r.Url,
		CreatedAt: created,
	}
	if r.ApplicationID.Valid {
		p.ApplicationID = new(r.ApplicationID.Int64)
	}

	return p, nil
}

// nullID returns id as a nullable database id.
func nullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: true}
}
