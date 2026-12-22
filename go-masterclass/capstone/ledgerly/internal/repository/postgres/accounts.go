package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"

	"example.com/ledgerly/internal/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("resource not found")

type Account struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	OwnerUserID    string `json:"owner_user_id"`
	Currency       string `json:"currency"`
	AvailableMinor int64  `json:"available_minor"`
	Status         string `json:"status"`
}

func (s *Store) CreateAccount(ctx context.Context, principal auth.Principal, currency string, openingMinor int64, key, requestID string) (Account, bool, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if openingMinor < 0 || key == "" {
		return Account{}, false, errors.New("non-negative opening balance and idempotency key required")
	}
	fingerprint := RequestFingerprint("account", currency, currency, openingMinor)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", principal.OrganizationID+"/POST /v1/accounts/"+key); err != nil {
		return Account{}, false, err
	}
	var priorHash, priorJSON []byte
	err = tx.QueryRow(ctx, "SELECT request_hash,response_json FROM idempotency_keys WHERE organization_id=$1 AND route='POST /v1/accounts' AND key=$2", principal.OrganizationID, key).Scan(&priorHash, &priorJSON)
	if err == nil {
		if !equalHash(priorHash, fingerprint[:]) {
			return Account{}, false, ErrConflict
		}
		var account Account
		if err := json.Unmarshal(priorJSON, &account); err != nil {
			return Account{}, false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Account{}, false, err
		}
		return account, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Account{}, false, err
	}
	id := uuid.NewString()
	var account Account
	err = tx.QueryRow(ctx, "INSERT INTO accounts(id,organization_id,owner_user_id,currency) VALUES($1,$2,$3,$4) RETURNING id::text,organization_id::text,owner_user_id::text,currency,available_minor,status", id, principal.OrganizationID, principal.UserID, currency).Scan(&account.ID, &account.OrganizationID, &account.OwnerUserID, &account.Currency, &account.AvailableMinor, &account.Status)
	if err != nil {
		return Account{}, false, err
	}
	var transferID any
	if openingMinor > 0 {
		clearingID := uuid.NewString()
		_, err = tx.Exec(ctx, "INSERT INTO accounts(id,organization_id,owner_user_id,currency,allow_overdraft,is_internal) VALUES($1,$2,$3,$4,true,true) ON CONFLICT (organization_id,currency) WHERE is_internal DO NOTHING", clearingID, principal.OrganizationID, principal.UserID, currency)
		if err != nil {
			return Account{}, false, err
		}
		var actualClearingID string
		var clearingBalance int64
		err = tx.QueryRow(ctx, "SELECT id::text,available_minor FROM accounts WHERE organization_id=$1 AND currency=$2 AND is_internal FOR UPDATE", principal.OrganizationID, currency).Scan(&actualClearingID, &clearingBalance)
		if err != nil {
			return Account{}, false, err
		}
		if clearingBalance < math.MinInt64+openingMinor {
			return Account{}, false, errors.New("clearing account balance overflow")
		}
		if _, err = tx.Exec(ctx, "UPDATE accounts SET available_minor=available_minor-$1 WHERE id=$2", openingMinor, actualClearingID); err != nil {
			return Account{}, false, err
		}
		if _, err = tx.Exec(ctx, "UPDATE accounts SET available_minor=$1 WHERE id=$2", openingMinor, id); err != nil {
			return Account{}, false, err
		}
		account.AvailableMinor = openingMinor
		transferID = uuid.NewString()
		eventID := uuid.NewString()
		_, err = tx.Exec(ctx, "INSERT INTO transfers(id,organization_id,from_account_id,to_account_id,currency,amount_minor,kind,status) VALUES($1,$2,$3,$4,$5,$6,'funding','posted')", transferID, principal.OrganizationID, actualClearingID, id, currency, openingMinor)
		if err != nil {
			return Account{}, false, err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO ledger_entries(transfer_id,organization_id,account_id,currency,side,amount_minor) VALUES($1,$2,$3,$4,'debit',$5),($1,$2,$6,$4,'credit',$5)", transferID, principal.OrganizationID, actualClearingID, currency, openingMinor, id); err != nil {
			return Account{}, false, err
		}
		payload, _ := json.Marshal(map[string]any{"event_id": eventID, "type": "account.funded", "account_id": id, "currency": currency, "amount_minor": openingMinor})
		if _, err = tx.Exec(ctx, "INSERT INTO outbox_events(id,organization_id,event_type,payload) VALUES($1,$2,'account.funded',$3)", eventID, principal.OrganizationID, payload); err != nil {
			return Account{}, false, err
		}
	}
	response, err := json.Marshal(account)
	if err != nil {
		return Account{}, false, err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO idempotency_keys(organization_id,route,key,request_hash,response_json,transfer_id) VALUES($1,'POST /v1/accounts',$2,$3,$4,$5)", principal.OrganizationID, key, fingerprint[:], response, transferID); err != nil {
		return Account{}, false, err
	}
	metadata := map[string]any{"currency": currency, "opening_balance_minor": openingMinor}
	raw, _ := json.Marshal(metadata)
	if _, err = tx.Exec(ctx, "INSERT INTO audit_logs(organization_id,actor_user_id,action,target_id,request_id,metadata) VALUES($1,$2,'account.created',$3,$4,$5)", principal.OrganizationID, principal.UserID, id, requestID, raw); err != nil {
		return Account{}, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Account{}, false, err
	}
	return account, false, nil
}

func (s *Store) Audit(ctx context.Context, principal auth.Principal, action, target, requestID string, metadata map[string]any) error {
	raw, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, "INSERT INTO audit_logs(organization_id,actor_user_id,action,target_id,request_id,metadata) VALUES($1,$2,$3,$4,$5,$6)", principal.OrganizationID, principal.UserID, action, target, requestID, raw)
	return err
}

func (s *Store) CreateWebhook(ctx context.Context, p auth.Principal, id, target string, encrypted []byte) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "INSERT INTO webhook_endpoints(id,organization_id,url,encrypted_secret) VALUES($1,$2,$3,$4)", id, p.OrganizationID, target, encrypted); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO audit_logs(organization_id,actor_user_id,action,target_id,request_id) VALUES($1,$2,'webhook.created',$3,'')", p.OrganizationID, p.UserID, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) GetAccount(ctx context.Context, principal auth.Principal, id string) (Account, error) {
	var a Account
	err := s.pool.QueryRow(ctx, "SELECT id::text,organization_id::text,owner_user_id::text,currency,available_minor,status FROM accounts WHERE id=$1 AND organization_id=$2 AND NOT is_internal AND ($3 <> 'customer' OR owner_user_id=$4)", id, principal.OrganizationID, principal.Role, principal.UserID).Scan(&a.ID, &a.OrganizationID, &a.OwnerUserID, &a.Currency, &a.AvailableMinor, &a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	return a, err
}

func (s *Store) AuditLogs(ctx context.Context, orgID string, limit int) ([]map[string]any, error) {
	if limit < 1 || limit > 200 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, "SELECT id,action,target_id,request_id,created_at FROM audit_logs WHERE organization_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2", orgID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var action, target, requestID string
		var created any
		if err := rows.Scan(&id, &action, &target, &requestID, &created); err != nil {
			return nil, err
		}
		result = append(result, map[string]any{"id": id, "action": action, "target_id": target, "request_id": requestID, "created_at": created})
	}
	return result, rows.Err()
}
