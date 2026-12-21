package main

import (
	"fmt"
	"strconv"
)

const (
	statePending = iota
	statePaid
	stateCancelled
)

func main() {
	const centsPerDollar = 100
	quantity, err := strconv.Atoi("3")
	if err != nil || quantity < 0 {
		fmt.Println("invalid quantity")
		return
	}
	unitCents := int64(1299)
	totalCents := unitCents * int64(quantity)
	fmt.Println("paid state:", statePaid, "items:", quantity)
	fmt.Println("total cents:", totalCents, "dollars:", float64(totalCents)/centsPerDollar)
}
