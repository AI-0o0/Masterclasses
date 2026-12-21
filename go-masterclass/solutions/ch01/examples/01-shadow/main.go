package main

import "fmt"

func main() {
	var attempts int
	var approved bool
	customer := "Mina"

	if customer := "Nadia"; customer != "" {
		fmt.Println("inside:", customer)
	}
	fmt.Println("outside:", customer, "attempts:", attempts, "approved:", approved)
}
