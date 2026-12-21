-- name: GetNote :one
SELECT id, title, body, created_at, updated_at FROM notes WHERE id = $1;

-- name: ListNotes :many
SELECT id, title, body, created_at, updated_at FROM notes ORDER BY updated_at DESC, id DESC LIMIT $1 OFFSET $2;
