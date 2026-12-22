package httpapi

import (
	"example.com/masterclass/auth-service-starter/internal/auth"
	"net/http"
)

type Server struct{ service *auth.Service }

func New(service *auth.Service) *Server { return &Server{service: service} }
func (s *Server) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "TODO: route request", http.StatusNotImplemented)
}
