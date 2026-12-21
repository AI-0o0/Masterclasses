package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/go-masterclass/ch02-pricequote/pricing"
)

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("pricequote", flag.ContinueOnError)
	flags.SetOutput(stderr)
	threshold := flags.Int64("discount-threshold", 10000, "subtotal cents required for discount")
	rate := flags.Int64("discount-bps", 500, "discount in basis points")
	output := flags.String("output", "", "also write quote to file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	rule, err := pricing.NewDiscountRule(*threshold, *rate)
	if err != nil {
		return err
	}
	if flags.NArg() == 0 || flags.NArg() > pricing.MaxLines {
		return fmt.Errorf("provide between 1 and %d quote lines", pricing.MaxLines)
	}
	lines := make([]pricing.Line, 0, flags.NArg())
	for _, raw := range flags.Args() {
		line, err := pricing.ParseLine(raw)
		if err != nil {
			return err
		}
		lines = append(lines, line)
	}
	issue, err := pricing.NewReferenceGenerator("QUOTE", 1)
	if err != nil {
		return err
	}
	quote, err := pricing.QuoteLines(lines, issue(), rule)
	if err != nil {
		return err
	}
	text := pricing.FormatQuote(quote)
	if _, err := io.WriteString(stdout, text); err != nil {
		return fmt.Errorf("write stdout: %w", err)
	}
	if *output == "" {
		return nil
	}
	return writeQuoteFile(*output, text)
}

func writeQuoteFile(path, text string) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	if _, err = io.WriteString(file, text); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}
	return nil
}
func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
