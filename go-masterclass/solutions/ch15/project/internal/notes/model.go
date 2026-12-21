package notes

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("note not found")

type Note struct {
	ID        int64
	Title     string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Repository interface {
	Create(context.Context, string, string) (Note, error)
	Get(context.Context, int64) (Note, error)
	List(context.Context, int, int) ([]Note, error)
	Update(context.Context, int64, string, string) (Note, error)
	Delete(context.Context, int64) error
}
