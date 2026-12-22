package domain

import "errors"

var (
	ErrInvalid  = errors.New("invalid note")
	ErrNotFound = errors.New("note not found")
	ErrConflict = errors.New("idempotency key conflict")
)

type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}
type Event struct {
	ID     string
	NoteID string
	Type   string
}
