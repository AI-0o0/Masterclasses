package httptransport

import (
	"encoding/json"
	"errors"
	"example.com/masterclass/refactored-notes/internal/domain"
	"example.com/masterclass/refactored-notes/internal/service"
	"net/http"
)

type Server struct {
	notes *service.Notes
	mux   *http.ServeMux
}
type createRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func New(notes *service.Notes) *Server {
	s := &Server{notes: notes, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /v1/notes", s.create)
	s.mux.HandleFunc("GET /v1/notes/{id}", s.get)
	return s
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input createRequest
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	note, err := s.notes.Create(r.Context(), r.Header.Get("Idempotency-Key"), input.Title, input.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(note)
}
func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	note, err := s.notes.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(note)
}
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		http.Error(w, "invalid note", http.StatusBadRequest)
	case errors.Is(err, domain.ErrConflict):
		http.Error(w, "idempotency conflict", http.StatusConflict)
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	default:
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
