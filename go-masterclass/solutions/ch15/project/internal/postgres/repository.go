package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"example.com/masterclass/observable-notes/internal/notes"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*Repository, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	config.MaxConns = 20
	config.MinConns = 2
	config.MaxConnLifetime = 30 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	return &Repository{pool: pool}, nil
}

func New(pool *pgxpool.Pool) *Repository                      { return &Repository{pool: pool} }
func (repository *Repository) Close()                         { repository.pool.Close() }
func (repository *Repository) Ping(ctx context.Context) error { return repository.pool.Ping(ctx) }

func (repository *Repository) Create(ctx context.Context, title, body string) (notes.Note, error) {
	return scan(repository.pool.QueryRow(ctx, `INSERT INTO notes (title, body) VALUES ($1, $2)
RETURNING id, title, body, created_at, updated_at`, title, body))
}

func (repository *Repository) Get(ctx context.Context, id int64) (notes.Note, error) {
	return scan(repository.pool.QueryRow(ctx, `SELECT id, title, body, created_at, updated_at FROM notes WHERE id = $1`, id))
}

func (repository *Repository) List(ctx context.Context, limit, offset int) ([]notes.Note, error) {
	if limit < 1 || limit > 200 {
		return nil, fmt.Errorf("limit must be between 1 and 200")
	}
	if offset < 0 {
		return nil, fmt.Errorf("offset must not be negative")
	}
	rows, err := repository.pool.Query(ctx, `SELECT id, title, body, created_at, updated_at
FROM notes ORDER BY updated_at DESC, id DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()
	result := make([]notes.Note, 0)
	for rows.Next() {
		var note notes.Note
		if err := rows.Scan(&note.ID, &note.Title, &note.Body, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		result = append(result, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}
	return result, nil
}

func (repository *Repository) Update(ctx context.Context, id int64, title, body string) (notes.Note, error) {
	return scan(repository.pool.QueryRow(ctx, `UPDATE notes SET title = $1, body = $2, updated_at = now()
WHERE id = $3 RETURNING id, title, body, created_at, updated_at`, title, body, id))
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.pool.Exec(ctx, "DELETE FROM notes WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}
	if result.RowsAffected() == 0 {
		return notes.ErrNotFound
	}
	return nil
}

func scan(row pgx.Row) (notes.Note, error) {
	var note notes.Note
	if err := row.Scan(&note.ID, &note.Title, &note.Body, &note.CreatedAt, &note.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notes.Note{}, notes.ErrNotFound
		}
		return notes.Note{}, err
	}
	return note, nil
}
