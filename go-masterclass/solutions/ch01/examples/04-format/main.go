package main

import "fmt"

func main() {
	customer := "Amina"
	reference := 42
	cents := int64(8750)
	fmt.Printf("customer: %s\n", customer)
	fmt.Printf("reference: %06d\n", reference)
	fmt.Printf("cents: %d\n", cents)
	fmt.Printf("display amount: %.2f\n", float64(cents)/100)
	fmt.Printf("name type: %T\n", customer)
}
