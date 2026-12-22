package main

import "fmt"

func transfer(balance, amount int64) (int64, error) {
	if amount <= 0 {
		return balance, fmt.Errorf("amount must be positive")
	}
	if amount > balance {
		return balance, fmt.Errorf("insufficient funds")
	}
	return balance - amount, nil
}

func main() { balance, err := transfer(5000, 1200); fmt.Printf("balance=%d err=%v\n", balance, err) }
