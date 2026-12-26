-- name: InsertPosting :one
INSERT INTO postings (application_id, url, created_at)
VALUES (?, ?, ?)
RETURNING *;

-- name: ListPostings :many
SELECT * FROM postings
ORDER BY id;

-- name: ListPostingsByApplication :many
SELECT * FROM postings
WHERE application_id = ?
ORDER BY id;

-- name: DeletePosting :execrows
DELETE FROM postings
WHERE id = ?;

-- name: DeletePostingsByApplication :exec
DELETE FROM postings
WHERE application_id = ?;
