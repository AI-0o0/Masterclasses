package ports

import (
	"context"
	"example.com/masterclass/refactored-notes/internal/domain"
)

type NoteStore interface {
	CreateIdempotent(context.Context, string, string, string, string) (domain.Note, error)
	Get(context.Context, string) (domain.Note, error)
}
