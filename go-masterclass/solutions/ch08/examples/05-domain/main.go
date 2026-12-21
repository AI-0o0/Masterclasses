package main

import "fmt"

type Money struct {
	Currency string
	Minor    int64
}

func Add(left, right Money) (Money, error) {
	if left.Currency != right.Currency {
		return Money{}, fmt.Errorf("currency mismatch: %s and %s", left.Currency, right.Currency)
	}
	return Money{Currency: left.Currency, Minor: left.Minor + right.Minor}, nil
}

func main() {
	total, err := Add(Money{Currency: "USD", Minor: 1250}, Money{Currency: "USD", Minor: 300})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %d\n", total.Currency, total.Minor)
}
