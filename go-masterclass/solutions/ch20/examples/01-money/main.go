package main

import (
	"errors"
	"fmt"
	"math"
)

type Money struct { Currency string; Minor int64 }
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency { return Money{}, errors.New("currency mismatch") }
	if other.Minor > 0 && m.Minor > math.MaxInt64-other.Minor || other.Minor < 0 && m.Minor < math.MinInt64-other.Minor { return Money{}, errors.New("amount overflow") }
	return Money{Currency:m.Currency, Minor:m.Minor+other.Minor}, nil
}
func main() { total, err := (Money{"USD", 1250}).Add(Money{"USD", 275}); fmt.Printf("currency=%s minor=%d err=%v\n", total.Currency, total.Minor, err) }
