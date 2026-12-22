package main

import "fmt"

type Server struct {
	Address string
	MaxBody int
}
type Option func(*Server) error

func WithAddress(address string) Option {
	return func(s *Server) error { s.Address = address; return nil }
}
func WithMaxBody(bytes int) Option {
	return func(s *Server) error {
		if bytes < 1 {
			return fmt.Errorf("max body must be positive")
		}
		s.MaxBody = bytes
		return nil
	}
}
func NewServer(options ...Option) (*Server, error) {
	s := &Server{Address: ":8080", MaxBody: 1 << 20}
	for _, option := range options {
		if err := option(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}
func main() {
	s, _ := NewServer(WithAddress(":9090"), WithMaxBody(4096))
	fmt.Printf("address=%s max_body=%d\n", s.Address, s.MaxBody)
}
