package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"example.com/masterclass/refactored-notes/internal/domain"
	"example.com/masterclass/refactored-notes/internal/ports"
)

type Notes struct{ store ports.NoteStore }

func New(store ports.NoteStore) *Notes { return &Notes{store: store} }
func (s *Notes) Create(ctx context.Context, key, title, body string) (domain.Note, error) {
	title = strings.TrimSpace(title)
	if key == "" || title == "" || len(title) > 120 || len(body) > 4000 {
		return domain.Note{}, domain.ErrInvalid
	}
	fingerprint := sha256.Sum256([]byte(title + "\x00" + body))
	return s.store.CreateIdempotent(ctx, key, hex.EncodeToString(fingerprint[:]), title, body)
}
func (s *Notes) Get(ctx context.Context, id string) (domain.Note, error) { return s.store.Get(ctx, id) }
