-- +goose Up
ALTER TABLE applications ADD COLUMN notes TEXT;
