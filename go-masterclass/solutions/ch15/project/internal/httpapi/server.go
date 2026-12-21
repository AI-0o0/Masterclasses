package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/masterclass/observable-notes/internal/notes"
	"example.com/masterclass/observable-notes/internal/observability"
)

type Server struct {
	repository notes.Repository
	readyCheck func(context.Context) error
}
type noteRequest struct {
	Title string
	Body  string
}

func New(repository notes.Repository, readyCheck func(context.Context) error, telemetry *observability.Bundle) http.Handler {
	server := &Server{repository: repository, readyCheck: readyCheck}
	mux := http.NewServeMux()
	register := func(pattern string, handler http.HandlerFunc) {
		mux.Handle(pattern, telemetry.Middleware(handler))
	}
	register("GET /health", server.health)
	register("GET /ready", server.ready)
	mux.Handle("GET /metrics", telemetry.MetricsHandler())
	register("GET /v1/notes", server.list)
	register("POST /v1/notes", server.create)
	register("GET /v1/notes/{id}", server.get)
	register("PUT /v1/notes/{id}", server.update)
	register("DELETE /v1/notes/{id}", server.delete)
	return mux
}

func (server *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (server *Server) ready(w http.ResponseWriter, r *http.Request) {
	if server.readyCheck == nil {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
	defer cancel()
	if err := server.readyCheck(ctx); err != nil {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) list(w http.ResponseWriter, r *http.Request) {
	limit, offset := 50, 0
	var err error
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid offset")
			return
		}
	}
	if limit < 1 || limit > 200 || offset < 0 {
		writeError(w, http.StatusBadRequest, "invalid pagination")
		return
	}
	values, err := server.repository.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list notes")
		return
	}
	result := make([]map[string]any, 0, len(values))
	for _, note := range values {
		result = append(result, noteJSON(note))
	}
	writeJSON(w, http.StatusOK, result)
}

func (server *Server) create(w http.ResponseWriter, r *http.Request) {
	request, ok := decode(w, r)
	if !ok {
		return
	}
	note, err := server.repository.Create(r.Context(), request.Title, request.Body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create note")
		return
	}
	w.Header().Set("Location", "/v1/notes/"+strconv.FormatInt(note.ID, 10))
	writeJSON(w, http.StatusCreated, noteJSON(note))
}

func (server *Server) get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	note, err := server.repository.Get(r.Context(), id)
	if errors.Is(err, notes.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load note")
		return
	}
	writeJSON(w, http.StatusOK, noteJSON(note))
}

func (server *Server) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	request, ok := decode(w, r)
	if !ok {
		return
	}
	note, err := server.repository.Update(r.Context(), id, request.Title, request.Body)
	if errors.Is(err, notes.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update note")
		return
	}
	writeJSON(w, http.StatusOK, noteJSON(note))
}

func (server *Server) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	if err := server.repository.Delete(r.Context(), id); errors.Is(err, notes.ErrNotFound) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete note")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decode(w http.ResponseWriter, r *http.Request) (noteRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request noteRequest
	if err := decoder.Decode(&request); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid JSON request")
		}
		return noteRequest{}, false
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request must contain one JSON value")
		return noteRequest{}, false
	}
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" || len(request.Title) > 200 || len(request.Body) > 63<<10 {
		writeError(w, http.StatusBadRequest, "invalid note title or body")
		return noteRequest{}, false
	}
	return request, true
}

func parseID(w http.ResponseWriter, value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid note ID")
		return 0, false
	}
	return id, true
}

func noteJSON(note notes.Note) map[string]any {
	return map[string]any{"id": note.ID, "title": note.Title, "body": note.Body, "created_at": note.CreatedAt, "updated_at": note.UpdatedAt}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": message}})
}
