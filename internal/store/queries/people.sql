-- name: InsertPerson :one
INSERT INTO people (name, company_id, email, phone, linkedin_url, notes, is_referrer, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: ListPeople :many
SELECT sqlc.embed(p), c.name AS company_name
FROM people p
LEFT JOIN companies c ON c.id = p.company_id
ORDER BY p.name COLLATE NOCASE, p.id;

-- name: GetPerson :one
SELECT sqlc.embed(p), c.name AS company_name
FROM people p
LEFT JOIN companies c ON c.id = p.company_id
WHERE p.id = ?;

-- name: UpdatePerson :execrows
UPDATE people
SET name = ?, company_id = ?, email = ?, phone = ?, linkedin_url = ?, notes = ?, is_referrer = ?, updated_at = ?
WHERE id = ?;

-- name: DeletePerson :execrows
DELETE FROM people
WHERE id = ?;
