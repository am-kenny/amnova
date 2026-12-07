-- +goose Up
CREATE TABLE postings (
  id              INTEGER PRIMARY KEY,
  application_id  INTEGER REFERENCES applications(id),
  url             TEXT NOT NULL,
  created_at      TEXT NOT NULL,
  UNIQUE (application_id, url)
);
