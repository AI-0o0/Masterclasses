package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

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
type Principal struct {
	UserID string
	Role   Role
}
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidInput       = errors.New("invalid registration input")
)

type Service struct {
	mu      sync.RWMutex
	secret  []byte
	users   map[string]User
	refresh map[[32]byte]refreshSession
}

type refreshSession struct {
	userID  string
	expires time.Time
}

func NewService(secret []byte) (*Service, error) {
	if len(secret) < 32 {
		return nil, errors.New("signing key must contain at least 32 bytes")
	}
	return &Service{secret: append([]byte(nil), secret...), users: make(map[string]User), refresh: make(map[[32]byte]refreshSession)}, nil
}

func (s *Service) Register(email, password string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) < 3 || !strings.Contains(email, "@") || len(password) < 12 || len(password) > 256 {
		return User{}, ErrInvalidInput
	}
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return User{}, fmt.Errorf("generate user ID: %w", err)
	}
	user := User{ID: base64.RawURLEncoding.EncodeToString(idBytes), Email: email, Role: RoleCustomer, passwordHash: hash}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[email]; exists {
		return User{}, ErrEmailTaken
	}
	s.users[email] = user
	return user, nil
}

func (s *Service) Login(email, password string) (TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	s.mu.RLock()
	user, exists := s.users[email]
	s.mu.RUnlock()
	if !exists || !verifyPassword(password, user.passwordHash) {
		return TokenPair{}, ErrInvalidCredentials
	}
	return s.newPair(user)
}

func (s *Service) newPair(user User) (TokenPair, error) {
	access, err := issueAccessToken(s.secret, user)
	if err != nil {
		return TokenPair{}, err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(refresh))
	s.mu.Lock()
	s.refresh[digest] = refreshSession{user.ID, time.Now().Add(7 * 24 * time.Hour)}
	s.mu.Unlock()
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *Service) Refresh(raw string) (TokenPair, error) {
	digest := sha256.Sum256([]byte(raw))
	s.mu.Lock()
	defer s.mu.Unlock()
	session, exists := s.refresh[digest]
	if !exists || time.Now().After(session.expires) {
		delete(s.refresh, digest)
		return TokenPair{}, ErrInvalidCredentials
	}
	var user User
	for _, candidate := range s.users {
		if candidate.ID == session.userID {
			user = candidate
			break
		}
	}
	if user.ID == "" {
		delete(s.refresh, digest)
		return TokenPair{}, ErrInvalidCredentials
	}
	access, err := issueAccessToken(s.secret, user)
	if err != nil {
		return TokenPair{}, err
	}
	rawNext := make([]byte, 32)
	if _, err := rand.Read(rawNext); err != nil {
		return TokenPair{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	next := base64.RawURLEncoding.EncodeToString(rawNext)
	nextDigest := sha256.Sum256([]byte(next))
	delete(s.refresh, digest)
	s.refresh[nextDigest] = refreshSession{user.ID, time.Now().Add(7 * 24 * time.Hour)}
	return TokenPair{AccessToken: access, RefreshToken: next}, nil
}

func (s *Service) Authenticate(raw string) (Principal, error) {
	return verifyAccessToken(s.secret, raw)
}

func (s *Service) PromoteToAuditor(email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	user, ok := s.users[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return ErrInvalidCredentials
	}
	user.Role = RoleAuditor
	s.users[user.Email] = user
	return nil
}
