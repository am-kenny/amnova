-- +goose Up
ALTER TABLE applications ADD COLUMN referred_by INTEGER REFERENCES people(id);
