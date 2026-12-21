-- name: CreateNote :one
INSERT INTO notes (title, body)
VALUES ($1, $2)
RETURNING id, title, body, created_at, updated_at;

-- name: GetNote :one
SELECT id, title, body, created_at, updated_at
FROM notes
WHERE id = $1;

-- name: ListNotes :many
SELECT id, title, body, created_at, updated_at
FROM notes
ORDER BY updated_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateNote :one
UPDATE notes
SET title = $1, body = $2, updated_at = now()
WHERE id = $3
RETURNING id, title, body, created_at, updated_at;

-- name: DeleteNote :execrows
DELETE FROM notes WHERE id = $1;
