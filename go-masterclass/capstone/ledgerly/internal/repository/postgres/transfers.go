package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"example.com/ledgerly/internal/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrConflict  = errors.New("idempotency conflict")
	ErrOverdraft = errors.New("insufficient funds")
	ErrCurrency  = errors.New("account currency mismatch")
	ErrDenied    = errors.New("forbidden")
)

type Transfer struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	FromAccountID  string    `json:"from_account_id"`
	ToAccountID    string    `json:"to_account_id"`
	Currency       string    `json:"currency"`
	AmountMinor    int64     `json:"amount_minor"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}
type TransferInput struct {
	Principal     auth.Principal
	FromAccountID string
	ToAccountID   string
	Currency      string
	AmountMinor   int64
	Key           string
	RequestID     string
	Fingerprint   [32]byte
}

type lockedAccount struct {
	ID, Owner, Currency, Status string
	Balance                     int64
	AllowOverdraft, Internal    bool
}

func (s *Store) Transfer(ctx context.Context, in TransferInput) (Transfer, bool, error) {
	if in.AmountMinor <= 0 || in.Key == "" {
		return Transfer{}, false, errors.New("positive amount and idempotency key required")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Transfer{}, false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", in.Principal.OrganizationID+"/POST /v1/transfers/"+in.Key); err != nil {
		return Transfer{}, false, err
	}
	if prior, found, err := readIdempotency(ctx, tx, in); err != nil {
		return Transfer{}, false, err
	} else if found {
		return prior, true, nil
	}
	rows, err := tx.Query(ctx, "SELECT id::text,owner_user_id::text,currency,status,available_minor,allow_overdraft,is_internal FROM accounts WHERE organization_id=$1 AND (id=$2 OR id=$3) ORDER BY id FOR UPDATE", in.Principal.OrganizationID, in.FromAccountID, in.ToAccountID)
	if err != nil {
		return Transfer{}, false, err
	}
	accounts := make(map[string]lockedAccount, 2)
	for rows.Next() {
		var a lockedAccount
		if err := rows.Scan(&a.ID, &a.Owner, &a.Currency, &a.Status, &a.Balance, &a.AllowOverdraft, &a.Internal); err != nil {
			rows.Close()
			return Transfer{}, false, err
		}
		accounts[a.ID] = a
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return Transfer{}, false, rowsErr
	}
	from, fromOK := accounts[in.FromAccountID]
	to, toOK := accounts[in.ToAccountID]
	if !fromOK || !toOK {
		return Transfer{}, false, ErrNotFound
	}
	if in.Principal.Role == auth.RoleCustomer && (from.Owner != in.Principal.UserID || to.Owner != in.Principal.UserID) {
		return Transfer{}, false, ErrDenied
	}
	if from.Internal || to.Internal {
		return Transfer{}, false, ErrDenied
	}
	if from.Status != "open" || to.Status != "open" {
		return Transfer{}, false, errors.New("account is not open")
	}
	if from.Currency != in.Currency || to.Currency != in.Currency {
		return Transfer{}, false, ErrCurrency
	}
	if !from.AllowOverdraft && from.Balance < in.AmountMinor {
		return Transfer{}, false, ErrOverdraft
	}
	if to.Balance > math.MaxInt64-in.AmountMinor {
		return Transfer{}, false, errors.New("account balance overflow")
	}
	if prior, found, err := readIdempotency(ctx, tx, in); err != nil {
		return Transfer{}, false, err
	} else if found {
		return prior, true, nil
	}
	id, eventID := uuid.NewString(), uuid.NewString()
	transfer := Transfer{ID: id, OrganizationID: in.Principal.OrganizationID, FromAccountID: in.FromAccountID, ToAccountID: in.ToAccountID, Currency: in.Currency, AmountMinor: in.AmountMinor, Status: "posted", CreatedAt: time.Now().UTC()}
	if _, err = tx.Exec(ctx, "UPDATE accounts SET available_minor=available_minor-$1 WHERE id=$2", in.AmountMinor, in.FromAccountID); err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "UPDATE accounts SET available_minor=available_minor+$1 WHERE id=$2", in.AmountMinor, in.ToAccountID); err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO transfers(id,organization_id,from_account_id,to_account_id,currency,amount_minor,status,created_at) VALUES($1,$2,$3,$4,$5,$6,'posted',$7)", id, in.Principal.OrganizationID, in.FromAccountID, in.ToAccountID, in.Currency, in.AmountMinor, transfer.CreatedAt); err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO ledger_entries(transfer_id,organization_id,account_id,currency,side,amount_minor) VALUES($1,$2,$3,$4,'debit',$5),($1,$2,$6,$4,'credit',$5)", id, in.Principal.OrganizationID, in.FromAccountID, in.Currency, in.AmountMinor, in.ToAccountID); err != nil {
		return Transfer{}, false, err
	}
	response, err := json.Marshal(transfer)
	if err != nil {
		return Transfer{}, false, err
	}
	payload, err := json.Marshal(map[string]any{"event_id": eventID, "transfer": transfer})
	if err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO idempotency_keys(organization_id,route,key,request_hash,response_json,transfer_id) VALUES($1,'POST /v1/transfers',$2,$3,$4,$5)", in.Principal.OrganizationID, in.Key, in.Fingerprint[:], response, id); err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO outbox_events(id,organization_id,event_type,payload) VALUES($1,$2,'transfer.posted',$3)", eventID, in.Principal.OrganizationID, payload); err != nil {
		return Transfer{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO audit_logs(organization_id,actor_user_id,action,target_id,request_id,metadata) VALUES($1,$2,'transfer.posted',$3,$4,jsonb_build_object('amount_minor',$5::bigint,'currency',$6::text))", in.Principal.OrganizationID, in.Principal.UserID, id, in.RequestID, in.AmountMinor, in.Currency); err != nil {
		return Transfer{}, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Transfer{}, false, err
	}
	return transfer, false, nil
}

func readIdempotency(ctx context.Context, tx pgx.Tx, in TransferInput) (Transfer, bool, error) {
	var fingerprint []byte
	var payload []byte
	err := tx.QueryRow(ctx, "SELECT request_hash,response_json FROM idempotency_keys WHERE organization_id=$1 AND route='POST /v1/transfers' AND key=$2", in.Principal.OrganizationID, in.Key).Scan(&fingerprint, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transfer{}, false, nil
	}
	if err != nil {
		return Transfer{}, false, err
	}
	if !equalHash(fingerprint, in.Fingerprint[:]) {
		return Transfer{}, false, ErrConflict
	}
	var transfer Transfer
	if err := json.Unmarshal(payload, &transfer); err != nil {
		return Transfer{}, false, fmt.Errorf("decode idempotent response: %w", err)
	}
	return transfer, true, nil
}
func equalHash(a, b []byte) bool { return len(a) == len(b) && string(a) == string(b) }

func (s *Store) GetTransfer(ctx context.Context, principal auth.Principal, id string) (Transfer, error) {
	var t Transfer
	err := s.pool.QueryRow(ctx, "SELECT id::text,organization_id::text,from_account_id::text,to_account_id::text,currency,amount_minor,status,created_at FROM transfers t WHERE id=$1 AND organization_id=$2 AND ($3<>'customer' OR (EXISTS(SELECT 1 FROM accounts a WHERE a.id=t.from_account_id AND a.organization_id=t.organization_id AND (a.is_internal OR a.owner_user_id=$4)) AND EXISTS(SELECT 1 FROM accounts a WHERE a.id=t.to_account_id AND a.organization_id=t.organization_id AND (a.is_internal OR a.owner_user_id=$4)) AND EXISTS(SELECT 1 FROM accounts a WHERE a.id IN (t.from_account_id,t.to_account_id) AND a.organization_id=t.organization_id AND NOT a.is_internal AND a.owner_user_id=$4)))", id, principal.OrganizationID, principal.Role, principal.UserID).Scan(&t.ID, &t.OrganizationID, &t.FromAccountID, &t.ToAccountID, &t.Currency, &t.AmountMinor, &t.Status, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transfer{}, ErrNotFound
	}
	return t, err
}

type Cursor struct {
	CreatedAt time.Time
	ID        string
}

func (s *Store) Transactions(ctx context.Context, p auth.Principal, accountID string, cursor *Cursor, limit int) ([]Transfer, *Cursor, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	query := "SELECT id::text,organization_id::text,from_account_id::text,to_account_id::text,currency,amount_minor,status,created_at FROM transfers t WHERE organization_id=$1 AND (from_account_id=$2 OR to_account_id=$2) AND ($3::timestamptz IS NULL OR (created_at,id)<($3,$4::uuid)) AND ($5<>'customer' OR (EXISTS(SELECT 1 FROM accounts a WHERE a.id=$2 AND a.organization_id=$1 AND a.owner_user_id=$6 AND NOT a.is_internal) AND EXISTS(SELECT 1 FROM accounts a WHERE a.id=t.from_account_id AND a.organization_id=$1 AND (a.is_internal OR a.owner_user_id=$6)) AND EXISTS(SELECT 1 FROM accounts a WHERE a.id=t.to_account_id AND a.organization_id=$1 AND (a.is_internal OR a.owner_user_id=$6)))) ORDER BY created_at DESC,id DESC LIMIT $7"
	var stamp any
	var id any
	if cursor != nil {
		stamp = cursor.CreatedAt
		id = cursor.ID
	}
	rows, err := s.pool.Query(ctx, query, p.OrganizationID, accountID, stamp, id, p.Role, p.UserID, limit+1)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	result := make([]Transfer, 0, limit+1)
	for rows.Next() {
		var t Transfer
		if err := rows.Scan(&t.ID, &t.OrganizationID, &t.FromAccountID, &t.ToAccountID, &t.Currency, &t.AmountMinor, &t.Status, &t.CreatedAt); err != nil {
			return nil, nil, err
		}
		result = append(result, t)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var next *Cursor
	if len(result) > limit {
		last := result[limit-1]
		next = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
		result = result[:limit]
	}
	return result, next, nil
}

func RequestFingerprint(from, to, currency string, minor int64) [32]byte {
	return sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d", from, to, currency, minor)))
}
