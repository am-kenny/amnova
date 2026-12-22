-- +goose Up
CREATE TABLE people (
  id            INTEGER PRIMARY KEY,
  name          TEXT NOT NULL,
  company_id    INTEGER REFERENCES companies(id) ON DELETE SET NULL,
  email         TEXT UNIQUE,
  phone         TEXT,
  linkedin_url  TEXT UNIQUE,
  notes         TEXT,
  is_referrer   BOOLEAN NOT NULL,
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL
);
CREATE INDEX people_company_id ON people(company_id);
