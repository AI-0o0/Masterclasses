package service

import (
	"context"
	"errors"
	"time"

	"example.com/ledgerly/internal/auth"
	"example.com/ledgerly/internal/domain"
)

var (
	ErrConflict  = errors.New("idempotency conflict")
	ErrOverdraft = errors.New("insufficient funds")
	ErrNotFound  = errors.New("resource not found")
	ErrDenied    = errors.New("forbidden")
)

type TransferCommand struct {
	Principal     auth.Principal
	FromAccountID string
	ToAccountID   string
	Money         domain.Money
	Key           string
	RequestID     string
	Fingerprint   [32]byte
}
type TransferResult struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	FromAccountID  string    `json:"from_account_id"`
	ToAccountID    string    `json:"to_account_id"`
	Currency       string    `json:"currency"`
	AmountMinor    int64     `json:"amount_minor"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}
type TransferRepository interface {
	Transfer(context.Context, TransferCommand) (TransferResult, bool, error)
}
type Transfers struct{ repository TransferRepository }

func NewTransfers(repository TransferRepository) *Transfers {
	return &Transfers{repository: repository}
}
func (s *Transfers) Execute(ctx context.Context, input TransferCommand) (TransferResult, bool, error) {
	if input.Principal.UserID == "" || input.Principal.OrganizationID == "" {
		return TransferResult{}, false, ErrDenied
	}
	switch input.Principal.Role {
	case auth.RoleAdmin, auth.RoleOperator, auth.RoleCustomer:
	default:
		return TransferResult{}, false, ErrDenied
	}
	if err := input.Money.ValidateTransfer(); err != nil {
		return TransferResult{}, false, err
	}
	if input.FromAccountID == input.ToAccountID {
		return TransferResult{}, false, errors.New("source and destination must differ")
	}
	return s.repository.Transfer(ctx, input)
}
