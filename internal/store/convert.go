package store

import (
	"database/sql"
	"time"
)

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

// nullID returns id as a nullable database id.
func nullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: true}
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
