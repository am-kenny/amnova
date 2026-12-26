-- name: InsertApplication :one
INSERT INTO applications (company_id, role, status, applied_at, referred_by, notes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: ListApplications :many
SELECT a.id, a.company_id, c.name AS company_name, a.role, a.status, a.applied_at, a.referred_by, p.name AS referred_by_name, a.notes, a.created_at, a.updated_at
FROM applications a
JOIN companies c ON c.id = a.company_id
LEFT JOIN people p ON p.id = a.referred_by
ORDER BY a.created_at DESC, a.id DESC;

-- name: GetApplication :one
SELECT a.id, a.company_id, c.name AS company_name, a.role, a.status, a.applied_at, a.referred_by, p.name AS referred_by_name, a.notes, a.created_at, a.updated_at
FROM applications a
JOIN companies c ON c.id = a.company_id
LEFT JOIN people p ON p.id = a.referred_by
WHERE a.id = ?;

-- name: UpdateApplication :exec
UPDATE applications
SET company_id = ?, role = ?, status = ?, applied_at = ?, referred_by = ?, notes = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteApplication :execrows
DELETE FROM applications
WHERE id = ?;
