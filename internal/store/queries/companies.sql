-- name: UpsertCompany :one
-- Returns the id of the company with this name, creating it if needed.
INSERT INTO companies (name, created_at, updated_at)
VALUES (?, ?, ?)
ON CONFLICT (name) DO UPDATE SET name = name
RETURNING id;

-- name: InsertCompany :one
INSERT INTO companies (name, created_at, updated_at)
VALUES (?, ?, ?)
RETURNING *;

-- name: ListCompanies :many
SELECT * FROM companies
ORDER BY name;

-- name: GetCompany :one
SELECT * FROM companies
WHERE id = ?;

-- name: UpdateCompany :exec
UPDATE companies
SET name = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteCompany :execrows
DELETE FROM companies
WHERE id = ?;
