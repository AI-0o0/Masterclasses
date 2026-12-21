package main

import (
	"errors"
	"fmt"
)

var (
	ErrCategoryRequired = errors.New("category is required")
	ErrAmountRequired   = errors.New("amount must be positive")
)

func validate(category string, cents int64) error {
	var problems []error
	if category == "" {
		problems = append(problems, ErrCategoryRequired)
	}
	if cents <= 0 {
		problems = append(problems, ErrAmountRequired)
	}
	return errors.Join(problems...)
}

func main() {
	err := validate("", 0)
	fmt.Println("has category error:", errors.Is(err, ErrCategoryRequired))
	fmt.Println("has amount error:", errors.Is(err, ErrAmountRequired))
	fmt.Println("valid input error is nil:", validate("travel", 2500) == nil)
}
