package main

import (
	"errors"
	"fmt"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

func debit(balanceCents, amountCents int64) (int64, error) {
	if amountCents <= 0 {
		return balanceCents, fmt.Errorf("amount must be positive")
	}
	if amountCents > balanceCents {
		return balanceCents, ErrInsufficientFunds
	}
	return balanceCents - amountCents, nil
}

func main() {
	balance, err := debit(5000, 7200)
	if errors.Is(err, ErrInsufficientFunds) {
		fmt.Println("declined; balance remains:", balance)
		return
	}
	fmt.Println("new balance:", balance)
}
