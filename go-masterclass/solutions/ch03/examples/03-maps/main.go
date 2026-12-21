package main

import (
	"fmt"
	"slices"
)

func main() {
	var totals map[string]int
	fmt.Println("nil lookup:", totals["ACME"], "length:", len(totals))
	totals = make(map[string]int)
	totals["ACME"] += 3
	totals["NORTH"] += 1
	value, found := totals["MISSING"]
	fmt.Println("missing:", value, found)
	customers := make([]string, 0, len(totals))
	for customer := range totals {
		customers = append(customers, customer)
	}
	slices.Sort(customers)
	for _, customer := range customers {
		fmt.Println(customer, totals[customer])
	}
}
