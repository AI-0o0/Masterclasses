package main

import "fmt"

type DiscountRule func(subtotalCents int64) int64

func totalCents(unitCents int64, quantities ...int) (total int64) {
	for _, quantity := range quantities {
		if quantity > 0 {
			total += unitCents * int64(quantity)
		}
	}
	return total
}

func quote(subtotal int64, discount DiscountRule) int64 {
	if discount == nil {
		return subtotal
	}
	return subtotal - discount(subtotal)
}

func main() {
	orders := []int{2, 3}
	subtotal := totalCents(500, orders...)
	weekend := func(cents int64) int64 { return cents / 10 }
	fmt.Println("subtotal cents:", subtotal)
	fmt.Println("after discount cents:", quote(subtotal, weekend))
}
