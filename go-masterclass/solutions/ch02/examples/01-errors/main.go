package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseQuantity(raw string) (int, error) {
	quantity, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse quantity: %w", err)
	}
	if quantity < 1 || quantity > 100 {
		return 0, errors.New("quantity must be between 1 and 100")
	}
	return quantity, nil
}

func main() {
	quantity, err := parseQuantity("3")
	if err != nil {
		fmt.Println("invalid order:", err)
		return
	}
	fmt.Println("accepted quantity:", quantity)
}
