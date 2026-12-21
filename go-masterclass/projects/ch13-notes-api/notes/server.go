package notes

import "net/http"

func NewHandler() http.Handler {
	// TODO: implement method-aware routes, validation, middleware, and an in-memory store.
	return http.NotFoundHandler()
}
