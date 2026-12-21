package httpapi

import (
	"example.com/masterclass/observable-notes/internal/notes"
	"net/http"
)

func New(repository notes.Repository) http.Handler {
	// TODO: register method-aware CRUD routes and validate HTTP requests.
	return http.NotFoundHandler()
}
