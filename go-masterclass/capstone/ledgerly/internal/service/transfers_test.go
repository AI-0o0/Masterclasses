package service

import (
	"context"
	"testing"
	"time"

	"example.com/ledgerly/internal/auth"
	"example.com/ledgerly/internal/domain"
)

type fakeRepository struct{ called bool }

func (f *fakeRepository) Transfer(_ context.Context, input TransferCommand) (TransferResult, bool, error) {
	f.called = true
	return TransferResult{ID: "transfer-1", Currency: input.Money.Currency, AmountMinor: input.Money.Minor, Status: "posted", CreatedAt: time.Unix(1, 0)}, false, nil
}
func TestTransferValidation(t *testing.T) {
	tests := []struct {
		name      string
		principal auth.Principal
		currency  string
		amount    int64
		from, to  string
		wantErr   bool
	}{
		{"positive", auth.Principal{UserID: "u", OrganizationID: "o", Role: auth.RoleOperator}, "USD", 25, "a", "b", false},
		{"negative", auth.Principal{UserID: "u", OrganizationID: "o", Role: auth.RoleOperator}, "USD", -1, "a", "b", true},
		{"currency", auth.Principal{UserID: "u", OrganizationID: "o", Role: auth.RoleOperator}, "US1", 1, "a", "b", true},
		{"same account", auth.Principal{UserID: "u", OrganizationID: "o", Role: auth.RoleOperator}, "USD", 1, "a", "a", true},
		{"denied role", auth.Principal{UserID: "u", OrganizationID: "o", Role: "guest"}, "USD", 1, "a", "b", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeRepository{}
			money, _ := domain.NewMoney(test.currency, test.amount)
			service := NewTransfers(repo)
			_, _, err := service.Execute(context.Background(), TransferCommand{Principal: test.principal, Money: money, FromAccountID: test.from, ToAccountID: test.to})
			if (err != nil) != test.wantErr {
				t.Fatalf("err=%v wantErr=%t", err, test.wantErr)
			}
			if repo.called == test.wantErr {
				t.Fatal("repository call did not match validation result")
			}
		})
	}
}
