package notes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const maxRequestBody = 64 << 10

var ErrNotFound = errors.New("note not found")

type Note struct {
	ID        string
	Title     string
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type createRequest struct {
	Title string
	Body  string
}
type memoryStore struct {
	mu     sync.RWMutex
	next   uint64
	values map[string]Note
}

type API struct {
	store    *memoryStore
	logger   *slog.Logger
	sequence atomic.Uint64
}

type requestIDKey struct{}

func NewHandler(logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	api := &API{store: &memoryStore{values: make(map[string]Note)}, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.health)
	mux.HandleFunc("GET /v1/notes", api.list)
	mux.HandleFunc("POST /v1/notes", api.create)
	mux.HandleFunc("GET /v1/notes/{id}", api.get)
	mux.HandleFunc("PUT /v1/notes/{id}", api.update)
	mux.HandleFunc("DELETE /v1/notes/{id}", api.delete)
	var handler http.Handler = mux
	handler = api.recoverPanics(handler)
	handler = api.logRequests(handler)
	handler = api.requestIDs(handler)
	return handler
}

func (api *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (api *API) list(w http.ResponseWriter, _ *http.Request) {
	values := api.store.list()
	response := make([]map[string]any, 0, len(values))
	for _, value := range values {
		response = append(response, toJSON(value))
	}
	writeJSON(w, http.StatusOK, response)
}

func (api *API) create(w http.ResponseWriter, r *http.Request) {
	request, status, err := decodeRequest(w, r)
	if err != nil {
		writeError(w, status, "invalid_request", "request body is invalid")
		return
	}
	request, err = validate(request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_note", err.Error())
		return
	}
	note := api.store.create(request)
	w.Header().Set("Location", "/v1/notes/"+note.ID)
	writeJSON(w, http.StatusCreated, toJSON(note))
}

func (api *API) get(w http.ResponseWriter, r *http.Request) {
	note, ok := api.store.get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	writeJSON(w, http.StatusOK, toJSON(note))
}

func (api *API) update(w http.ResponseWriter, r *http.Request) {
	request, status, err := decodeRequest(w, r)
	if err != nil {
		writeError(w, status, "invalid_request", "request body is invalid")
		return
	}
	request, err = validate(request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_note", err.Error())
		return
	}
	note, ok := api.store.update(r.PathValue("id"), request)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	writeJSON(w, http.StatusOK, toJSON(note))
}

func (api *API) delete(w http.ResponseWriter, r *http.Request) {
	if !api.store.delete(r.PathValue("id")) {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (createRequest, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request createRequest
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return createRequest{}, http.StatusRequestEntityTooLarge, err
		}
		return createRequest{}, http.StatusBadRequest, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return createRequest{}, http.StatusBadRequest, errors.New("request must contain one JSON value")
	}
	return request, http.StatusOK, nil
}

func validate(request createRequest) (createRequest, error) {
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" {
		return createRequest{}, errors.New("title is required")
	}
	if len(request.Title) > 200 {
		return createRequest{}, errors.New("title is too long")
	}
	if len(request.Body) > maxRequestBody-1024 {
		return createRequest{}, errors.New("body is too long")
	}
	return request, nil
}

func toJSON(note Note) map[string]any {
	return map[string]any{"id": note.ID, "title": note.Title, "body": note.Body, "created_at": note.CreatedAt.Format(time.RFC3339Nano), "updated_at": note.UpdatedAt.Format(time.RFC3339Nano)}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func (store *memoryStore) create(request createRequest) Note {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.next++
	now := time.Now().UTC()
	note := Note{ID: fmt.Sprintf("n-%d", store.next), Title: request.Title, Body: request.Body, CreatedAt: now, UpdatedAt: now}
	store.values[note.ID] = note
	return note
}

func (store *memoryStore) get(id string) (Note, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	note, ok := store.values[id]
	return note, ok
}

func (store *memoryStore) update(id string, request createRequest) (Note, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	note, ok := store.values[id]
	if !ok {
		return Note{}, false
	}
	note.Title, note.Body, note.UpdatedAt = request.Title, request.Body, time.Now().UTC()
	store.values[id] = note
	return note, true
}

func (store *memoryStore) delete(id string) bool {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.values[id]; !ok {
		return false
	}
	delete(store.values, id)
	return true
}

func (store *memoryStore) list() []Note {
	store.mu.RLock()
	values := make([]Note, 0, len(store.values))
	for _, note := range store.values {
		values = append(values, note)
	}
	store.mu.RUnlock()
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (api *API) requestIDs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := fmt.Sprintf("req-%d", api.sequence.Add(1))
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (api *API) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		api.logger.InfoContext(r.Context(), "http request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(started))
	})
}

func (api *API) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				api.logger.ErrorContext(r.Context(), "handler panic", "panic", recovered)
				writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
