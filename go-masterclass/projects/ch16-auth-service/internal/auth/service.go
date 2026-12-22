package auth

import "errors"

type Role string

const (
	RoleCustomer Role = "customer"
	RoleAuditor  Role = "auditor"
)

type User struct {
	ID, Email    string
	Role         Role
	passwordHash string
}
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidInput       = errors.New("invalid registration input")
)

type Service struct{}

func NewService(secret []byte) (*Service, error) {
	return nil, errors.New("TODO: validate and copy signing key")
}
func (s *Service) Register(email, password string) (User, error) { return User{}, ErrInvalidInput }
func (s *Service) Login(email, password string) (TokenPair, error) {
	return TokenPair{}, ErrInvalidCredentials
}
func (s *Service) Refresh(raw string) (TokenPair, error) { return TokenPair{}, ErrInvalidCredentials }
func (s *Service) Authenticate(raw string) (Principal, error) {
	return Principal{}, ErrInvalidCredentials
}
