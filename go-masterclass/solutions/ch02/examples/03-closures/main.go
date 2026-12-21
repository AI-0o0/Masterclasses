package main

import "fmt"

func nextInvoiceNumber(prefix string, start int) func() string {
	next := start
	return func() string {
		number := fmt.Sprintf("%s-%04d", prefix, next)
		next++
		return number
	}
}

func main() {
	issue := nextInvoiceNumber("INV", 12)
	fmt.Println(issue())
	fmt.Println(issue())
}
