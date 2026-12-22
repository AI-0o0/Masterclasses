package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/ledgerly/internal/auth"
	"github.com/jackc/pgx/v5/pgconn"
)

type LoginRecord struct {
	Principal    auth.Principal
	PasswordHash string
}

func (s *Store) Register(ctx context.Context, organizationID, userID, name, email, passwordHash string) (auth.Principal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.Principal{}, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "INSERT INTO organizations(id,name) VALUES($1,$2)", organizationID, strings.TrimSpace(name)); err != nil {
		return auth.Principal{}, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO users(id,email,password_hash) VALUES($1,$2,$3)", userID, strings.ToLower(strings.TrimSpace(email)), passwordHash); err != nil {
		return auth.Principal{}, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO memberships(organization_id,user_id,role) VALUES($1,$2,'admin')", organizationID, userID); err != nil {
		return auth.Principal{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return auth.Principal{}, mapEmailConflict(err)
	}
	return auth.Principal{UserID: userID, OrganizationID: organizationID, Role: auth.RoleAdmin}, nil
}
func mapEmailConflict(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "users_email_lower") {
		return errors.New("email already registered")
	}
	return err
}
func (s *Store) LoginRecord(ctx context.Context, email string) (LoginRecord, error) {
	var record LoginRecord
	query := "SELECT u.id::text,m.organization_id::text,m.role,u.password_hash FROM users u JOIN memberships m ON m.user_id=u.id WHERE lower(u.email)=lower($1) AND u.disabled_at IS NULL ORDER BY m.created_at LIMIT 1"
	err := s.pool.QueryRow(ctx, query, strings.TrimSpace(email)).Scan(&record.Principal.UserID, &record.Principal.OrganizationID, &record.Principal.Role, &record.PasswordHash)
	if err != nil {
		return LoginRecord{}, fmt.Errorf("find login record: %w", err)
	}
	return record, nil
}
func (s *Store) SaveRefresh(ctx context.Context, digest []byte, principal auth.Principal, expiry time.Time) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO refresh_tokens(digest,user_id,organization_id,expires_at) VALUES($1,$2,$3,$4)", digest, principal.UserID, principal.OrganizationID, expiry)
	return err
}
func (s *Store) RotateRefresh(ctx context.Context, digest, nextDigest []byte, expiry time.Time) (auth.Principal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.Principal{}, err
	}
	defer tx.Rollback(ctx)
	query := "SELECT r.user_id::text,r.organization_id::text,m.role FROM refresh_tokens r JOIN memberships m ON m.user_id=r.user_id AND m.organization_id=r.organization_id JOIN users u ON u.id=r.user_id WHERE r.digest=$1 AND r.consumed_at IS NULL AND r.expires_at>now() AND u.disabled_at IS NULL FOR UPDATE OF r"
	var principal auth.Principal
	err = tx.QueryRow(ctx, query, digest).Scan(&principal.UserID, &principal.OrganizationID, &principal.Role)
	if err != nil {
		return auth.Principal{}, errors.New("invalid refresh token")
	}
	if _, err = tx.Exec(ctx, "UPDATE refresh_tokens SET consumed_at=now() WHERE digest=$1", digest); err != nil {
		return auth.Principal{}, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO refresh_tokens(digest,user_id,organization_id,expires_at) VALUES($1,$2,$3,$4)", nextDigest, principal.UserID, principal.OrganizationID, expiry); err != nil {
		return auth.Principal{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return auth.Principal{}, err
	}
	return principal, nil
}
