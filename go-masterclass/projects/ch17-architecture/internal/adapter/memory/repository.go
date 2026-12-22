package memory

import (
	"context"
	"fmt"
	"sync"

	"example.com/masterclass/refactored-notes/internal/domain"
)

type entry struct {
	fingerprint string
	note        domain.Note
}
type Repository struct {
	publishMu sync.Mutex
	mu        sync.Mutex
	notes     map[string]domain.Note
	keys      map[string]entry
	events    []domain.Event
	next      int
}

func New() *Repository {
	return &Repository{notes: make(map[string]domain.Note), keys: make(map[string]entry)}
}
func (r *Repository) CreateIdempotent(ctx context.Context, key, fingerprint, title, body string) (domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return domain.Note{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.keys[key]; ok {
		if existing.fingerprint != fingerprint {
			return domain.Note{}, domain.ErrConflict
		}
		return existing.note, nil
	}
	r.next++
	note := domain.Note{ID: fmt.Sprintf("note-%04d", r.next), Title: title, Body: body}
	r.notes[note.ID] = note
	r.keys[key] = entry{fingerprint: fingerprint, note: note}
	r.events = append(r.events, domain.Event{ID: fmt.Sprintf("event-%04d", r.next), NoteID: note.ID, Type: "note.created"})
	return note, nil
}
func (r *Repository) Get(ctx context.Context, id string) (domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return domain.Note{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	note, ok := r.notes[id]
	if !ok {
		return domain.Note{}, domain.ErrNotFound
	}
	return note, nil
}

// PublishPending is a single-worker teaching adapter. It serializes publishers
// without holding the repository lock during user code. Ack removes only the
// successfully published head; a crash before Ack deliberately allows replay.
func (r *Repository) PublishPending(publish func(domain.Event) error) error {
	r.publishMu.Lock()
	defer r.publishMu.Unlock()
	for {
		r.mu.Lock()
		if len(r.events) == 0 {
			r.mu.Unlock()
			return nil
		}
		event := r.events[0]
		r.mu.Unlock()
		if err := publish(event); err != nil {
			return err
		}
		r.mu.Lock()
		r.events = r.events[1:]
		r.mu.Unlock()
	}
}
