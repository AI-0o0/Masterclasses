package main

import (
	"errors"
	"fmt"
)

func quoteTotal(unitCents int64, quantity int, discountBPS int64) (int64, error) {
	if unitCents < 0 || quantity < 0 || discountBPS < 0 || discountBPS > 10_000 {
		return 0, errors.New("invalid quote input")
	}
	subtotal := unitCents * int64(quantity)
	return subtotal - subtotal*discountBPS/10_000, nil
}

func main() {
	total, err := quoteTotal(1299, 3, 500)
	if err != nil {
		fmt.Println("quote failed:", err)
		return
	}
	fmt.Println("total cents:", total)
}
