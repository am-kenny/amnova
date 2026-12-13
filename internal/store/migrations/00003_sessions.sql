-- +goose Up
-- The table scs's SQLite store expects
CREATE TABLE sessions (
  token   TEXT PRIMARY KEY,
  data    BLOB NOT NULL,
  expiry  REAL NOT NULL
);
CREATE INDEX sessions_expiry ON sessions(expiry);
