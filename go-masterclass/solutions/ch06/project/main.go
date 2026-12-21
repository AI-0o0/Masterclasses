package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"example.com/go-masterclass/ch06-expenses/expense"
)

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: expenses add FILE CATEGORY AMOUNT_CENTS DESCRIPTION | list FILE | total FILE")
	}
	command, path := args[0], args[1]
	items, err := load(path)
	if err != nil {
		return err
	}
	switch command {
	case "add":
		if len(args) != 5 {
			return fmt.Errorf("usage: expenses add FILE CATEGORY AMOUNT_CENTS DESCRIPTION")
		}
		cents, parseErr := strconv.ParseInt(args[3], 10, 64)
		if parseErr != nil {
			return fmt.Errorf("parse amount cents: %w", parseErr)
		}
		next, addErr := expense.Add(items, expense.Expense{Category: args[2], AmountCents: cents, Description: args[4]})
		if addErr != nil {
			return fmt.Errorf("validate expense: %w", addErr)
		}
		if saveErr := expense.Save(path, next); saveErr != nil {
			return saveErr
		}
		_, err = fmt.Fprintf(stdout, "added %s: %d cents\n", args[2], cents)
		return err
	case "list":
		if len(args) != 2 {
			return fmt.Errorf("usage: expenses list FILE")
		}
		if len(items) == 0 {
			_, err = fmt.Fprintln(stdout, "no expenses")
			return err
		}
		for _, item := range items {
			if _, err := fmt.Fprintf(stdout, "%s: %d cents — %s\n", item.Category, item.AmountCents, item.Description); err != nil {
				return err
			}
		}
		return nil
	case "total":
		if len(args) != 2 {
			return fmt.Errorf("usage: expenses total FILE")
		}
		cents, totalErr := expense.Total(items)
		if totalErr != nil {
			return fmt.Errorf("total expenses: %w", totalErr)
		}
		_, err = fmt.Fprintf(stdout, "%d cents\n", cents)
		return err
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}
func load(path string) ([]expense.Expense, error) {
	items, err := expense.Load(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load expense file: %w", err)
	}
	return items, nil
}
func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
