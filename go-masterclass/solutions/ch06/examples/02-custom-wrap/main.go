package main

import (
	"errors"
	"fmt"
)

type FieldError struct {
	Field string
	Value string
}

func (problem *FieldError) Error() string {
	return fmt.Sprintf("invalid %s value %q", problem.Field, problem.Value)
}

func parseAmount(raw string) error {
	if raw == "" {
		return &FieldError{Field: "amount_cents", Value: raw}
	}
	return nil
}

func validateRequest(raw string) error {
	if err := parseAmount(raw); err != nil {
		return fmt.Errorf("validate expense: %w", err)
	}
	return nil
}

func main() {
	err := validateRequest("")
	var fieldErr *FieldError
	if errors.As(err, &fieldErr) {
		fmt.Println("field:", fieldErr.Field)
	}
	fmt.Println("error:", err)
}
