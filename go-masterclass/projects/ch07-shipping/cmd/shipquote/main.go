package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/masterclass/shipping/shipping"
)

func main() {
	service := flag.String("service", "local", "local or express")
	grams := flag.Int64("grams", 0, "parcel weight in grams")
	flag.Parse()
	quote, err := shipping.QuoteCents(*grams, shipping.Service(*service))
	if err != nil {
		fmt.Fprintln(os.Stderr, "quote:", err)
		os.Exit(1)
	}
	fmt.Printf("quote_cents=%d\n", quote)
}
