package expense

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

var (
	ErrInvalidExpense = errors.New("invalid expense")
)

type ValidationError struct {
	Field  string
	Reason string
}

func (problem *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", problem.Field, problem.Reason)
}
func (problem *ValidationError) Unwrap() error { return ErrInvalidExpense }

type Expense struct {
	Category    string
	AmountCents int64
	Description string
}

func (item Expense) Validate() error {
	var problems []error
	if strings.TrimSpace(item.Category) == "" {
		problems = append(problems, &ValidationError{Field: "category", Reason: "must not be blank"})
	}
	if item.AmountCents <= 0 {
		problems = append(problems, &ValidationError{Field: "amount_cents", Reason: "must be positive"})
	}
	if strings.TrimSpace(item.Description) == "" {
		problems = append(problems, &ValidationError{Field: "description", Reason: "must not be blank"})
	}
	if len(problems) == 0 {
		return nil
	}
	return errors.Join(problems...)
}
func Add(existing []Expense, item Expense) ([]Expense, error) {
	if err := item.Validate(); err != nil {
		return nil, err
	}
	result := make([]Expense, len(existing), len(existing)+1)
	copy(result, existing)
	result = append(result, item)
	return result, nil
}
func Total(items []Expense) (int64, error) {
	var total int64
	for i, item := range items {
		if err := item.Validate(); err != nil {
			return 0, fmt.Errorf("expense %d: %w", i+1, err)
		}
		if total > math.MaxInt64-item.AmountCents {
			return 0, fmt.Errorf("total at expense %d: amount overflow", i+1)
		}
		total += item.AmountCents
	}
	return total, nil
}
