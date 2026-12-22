package domain

import (
	"errors"
	"math"
	"testing"
)

func TestMoneyArithmetic(t *testing.T) {
	tests := []struct {
		name        string
		left, right Money
		want        int64
		wantErr     error
	}{
		{"add", Money{"USD", 1250}, Money{"USD", 275}, 1525, nil},
		{"currency mismatch", Money{"USD", 10}, Money{"EUR", 2}, 0, ErrCurrencyMismatch},
		{"overflow", Money{"USD", math.MaxInt64}, Money{"USD", 1}, 0, ErrOverflow},
		{"underflow", Money{"USD", math.MinInt64}, Money{"USD", -1}, 0, ErrOverflow},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.left.Add(test.right)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("err=%v want=%v", err, test.wantErr)
			}
			if err == nil && got.Minor != test.want {
				t.Fatalf("got=%d want=%d", got.Minor, test.want)
			}
		})
	}
}

func TestNewMoneyAndTransfer(t *testing.T) {
	if money, err := NewMoney("usd", 50); err != nil || money.Currency != "USD" {
		t.Fatalf("money=%+v err=%v", money, err)
	}
	if _, err := NewMoney("US1", 1); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("currency error=%v", err)
	}
	if err := (Money{"USD", 0}).ValidateTransfer(); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("amount error=%v", err)
	}
}

func TestMoneySubtraction(t *testing.T) {
	tests := []struct {
		name string
		left, right Money
		want int64
		wantErr error
	}{
		{name: "subtract minor units", left: Money{"USD", 900}, right: Money{"USD", 275}, want: 625},
		{name: "currency mismatch", left: Money{"USD", 900}, right: Money{"EUR", 275}, wantErr: ErrCurrencyMismatch},
		{name: "minimum integer cannot be negated", left: Money{"USD", 900}, right: Money{"USD", math.MinInt64}, wantErr: ErrOverflow},
		{name: "subtraction underflow", left: Money{"USD", math.MinInt64}, right: Money{"USD", 1}, wantErr: ErrOverflow},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.left.Sub(test.right)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("err=%v want=%v", err, test.wantErr)
			}
			if err == nil && got.Minor != test.want {
				t.Fatalf("got=%d want=%d", got.Minor, test.want)
			}
		})
	}
}

func TestValidateTransferPositiveAmount(t *testing.T) {
	if err := (Money{"USD", 1}).ValidateTransfer(); err != nil {
		t.Fatalf("positive transfer rejected: %v", err)
	}
	if err := (Money{"USD", -1}).ValidateTransfer(); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("negative transfer error=%v", err)
	}
}
