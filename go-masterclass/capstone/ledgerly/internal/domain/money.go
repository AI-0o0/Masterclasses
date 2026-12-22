package domain

import (
	"errors"
	"math"
	"strings"
)

var (
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrOverflow         = errors.New("money overflow")
	ErrInvalidAmount    = errors.New("amount must be positive")
)

type Money struct {
	Currency string
	Minor    int64
}

func NewMoney(currency string, minor int64) (Money, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 || currency[0] < 'A' || currency[0] > 'Z' || currency[1] < 'A' || currency[1] > 'Z' || currency[2] < 'A' || currency[2] > 'Z' {
		return Money{}, ErrInvalidCurrency
	}
	return Money{Currency: currency, Minor: minor}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	if other.Minor > 0 && m.Minor > math.MaxInt64-other.Minor || other.Minor < 0 && m.Minor < math.MinInt64-other.Minor {
		return Money{}, ErrOverflow
	}
	return Money{Currency: m.Currency, Minor: m.Minor + other.Minor}, nil
}

func (m Money) Sub(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	if other.Minor == math.MinInt64 {
		return Money{}, ErrOverflow
	}
	return m.Add(Money{Currency: other.Currency, Minor: -other.Minor})
}

func (m Money) ValidateTransfer() error {
	if m.Minor <= 0 {
		return ErrInvalidAmount
	}
	return nil
}
