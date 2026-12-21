package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"example.com/go-masterclass/ch05-paymentsim/payments"
)

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) != 3 || args[0] != "simulate" {
		return fmt.Errorf("usage: paymentsim simulate METHOD AMOUNT_CENTS")
	}
	amount, err := strconv.ParseInt(args[2], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid amount cents: %w", err)
	}
	methods := map[string]payments.PaymentMethod{"card": payments.Card{}, "bank": payments.BankTransfer{}, "credit": payments.StoreCredit{}}
	method, ok := methods[args[1]]
	if !ok {
		return fmt.Errorf("unknown method %q (choose card, bank, or credit)", args[1])
	}
	receipt, err := (payments.Simulator{}).Process(method, amount)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, receipt.String())
	return err
}
func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
