package postgres

import (
	"context"
	"example.com/masterclass/persistent-notes/internal/notes"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*Repository, error) { /* TODO: parse pool config, set bounds, ping */
	return nil, nil
}
func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }
func (repository *Repository) Close()    { repository.pool.Close() }
func (repository *Repository) Create(context.Context, string, string) (notes.Note, error) {
	return notes.Note{}, nil /* TODO */
}
func (repository *Repository) Get(context.Context, int64) (notes.Note, error) {
	return notes.Note{}, nil /* TODO */
}
func (repository *Repository) List(context.Context, int, int) ([]notes.Note, error) {
	return nil, nil /* TODO */
}
func (repository *Repository) Update(context.Context, int64, string, string) (notes.Note, error) {
	return notes.Note{}, nil /* TODO */
}
func (repository *Repository) Delete(context.Context, int64) error { return nil /* TODO */ }
