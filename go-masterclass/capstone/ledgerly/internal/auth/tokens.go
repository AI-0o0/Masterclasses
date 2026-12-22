package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleAuditor  Role = "auditor"
	RoleCustomer Role = "customer"
)

type Principal struct {
	UserID         string
	OrganizationID string
	Role           Role
}
type claims struct {
	OrganizationID string `json:"org_id"`
	Role           Role   `json:"role"`
	jwt.RegisteredClaims
}
type Manager struct{ secret []byte }

func NewManager(secret []byte) (*Manager, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT signing key must contain 32 bytes")
	}
	return &Manager{secret: append([]byte(nil), secret...)}, nil
}

func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 256 {
		return "", errors.New("password length must be 12 to 256 bytes")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
	return "$argon2id$v=19$m=65536,t=2,p=2$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(sum), nil
}
func VerifyPassword(password, record string) bool {
	if len(password) < 12 || len(password) > 256 {
		return false
	}
	parts := strings.Split(record, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=2,p=2" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != 16 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
func (m *Manager) Issue(principal Principal) (string, time.Time, error) {
	now := time.Now()
	expiry := now.Add(15 * time.Minute)
	c := claims{OrganizationID: principal.OrganizationID, Role: principal.Role, RegisteredClaims: jwt.RegisteredClaims{Issuer: "ledgerly", Subject: principal.UserID, Audience: jwt.ClaimStrings{"ledgerly-api"}, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(expiry)}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.secret)
	return token, expiry, err
}
func (m *Manager) Verify(raw string) (Principal, error) {
	c := &claims{}
	token, err := jwt.ParseWithClaims(raw, c, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected method")
		}
		return m.secret, nil
	}, jwt.WithIssuer("ledgerly"), jwt.WithAudience("ledgerly-api"), jwt.WithExpirationRequired())
	if err != nil || token == nil || !token.Valid || c.Subject == "" || c.OrganizationID == "" {
		return Principal{}, errors.New("invalid access token")
	}
	return Principal{UserID: c.Subject, OrganizationID: c.OrganizationID, Role: c.Role}, nil
}
func NewRefreshToken() (string, [32]byte, error) {
	var zero [32]byte
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", zero, fmt.Errorf("generate refresh token: %w", err)
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	return value, sha256.Sum256([]byte(value)), nil
}
