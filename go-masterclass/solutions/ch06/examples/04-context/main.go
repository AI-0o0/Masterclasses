package main

import (
	"errors"
	"fmt"
)

var ErrRecordMissing = errors.New("record not found")

func loadExpense(reference string) error {
	return fmt.Errorf("load expense %q: %w", reference, ErrRecordMissing)
}

func run(reference string) error {
	if err := loadExpense(reference); err != nil {
		return fmt.Errorf("list command: %w", err)
	}
	return nil
}

func main() {
	err := run("EXP-41")
	fmt.Println("not found:", errors.Is(err, ErrRecordMissing))
	fmt.Println("context:", err)
}
