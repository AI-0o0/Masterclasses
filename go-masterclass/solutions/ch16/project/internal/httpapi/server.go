package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"example.com/masterclass/auth-service/internal/auth"
)

type authService interface {
	Register(string, string) (auth.User, error)
	Login(string, string) (auth.TokenPair, error)
	Refresh(string) (auth.TokenPair, error)
	Authenticate(string) (auth.Principal, error)
}

type Server struct {
	auth authService
	mux  *http.ServeMux
}
type principalKey struct{}
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func New(service authService) *Server {
	s := &Server{auth: service, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /v1/auth/register", s.register)
	s.mux.HandleFunc("POST /v1/auth/login", s.login)
	s.mux.HandleFunc("POST /v1/auth/refresh", s.refresh)
	s.mux.Handle("GET /v1/me", s.authenticated(http.HandlerFunc(s.me)))
	s.mux.Handle("GET /v1/audit", s.requireRole(auth.RoleAuditor, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "invalid request", http.StatusBadRequest)
		}
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	user, err := s.auth.Register(input.Email, input.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidInput) || errors.Is(err, auth.ErrEmailTaken) {
			http.Error(w, "registration not accepted", http.StatusBadRequest)
			return
		}
		http.Error(w, "registration unavailable", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": user.ID, "role": string(user.Role)})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if !decode(w, r, &input) {
		return
	}
	pair, err := s.auth.Login(input.Email, input.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, pair)
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest
	if !decode(w, r, &input) {
		return
	}
	pair, err := s.auth.Refresh(input.RefreshToken)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, pair)
}

func (s *Server) authenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		principal, err := s.auth.Authenticate(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(contextWithPrincipal(r, principal)))
	})
}

func contextWithPrincipal(r *http.Request, principal auth.Principal) context.Context {
	return context.WithValue(r.Context(), principalKey{}, principal)
}

func (s *Server) requireRole(role auth.Role, next http.Handler) http.Handler {
	return s.authenticated(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal := r.Context().Value(principalKey{}).(auth.Principal)
		if principal.Role != role {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	principal := r.Context().Value(principalKey{}).(auth.Principal)
	writeJSON(w, http.StatusOK, map[string]string{"user_id": principal.UserID, "role": string(principal.Role)})
}
