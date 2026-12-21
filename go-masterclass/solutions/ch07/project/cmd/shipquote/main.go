package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/masterclass/shipping/shipping"
)

func run(args []string, stdout, stderr *os.File) int {
	flags := flag.NewFlagSet("shipquote", flag.ContinueOnError)
	flags.SetOutput(stderr)
	serviceName := flags.String("service", "local", "local or express")
	grams := flags.Int64("grams", 0, "parcel weight in grams")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	quote, err := shipping.QuoteCents(*grams, shipping.Service(*serviceName))
	if err != nil {
		fmt.Fprintln(stderr, "quote:", err)
		return 1
	}
	fmt.Fprintf(stdout, "quote_cents=%d\n", quote)
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
