package pricing

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	MaxUnitCents int64 = 10_000_000
	MaxQuantity        = 1_000
	MaxLines           = 100
)

type Line struct {
	Name      string
	UnitCents int64
	Quantity  int
}
type Quote struct {
	Reference     string
	Lines         []Line
	SubtotalCents int64
	DiscountCents int64
	TotalCents    int64
}
type DiscountRule func(int64) int64

func ParseLine(raw string) (Line, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 3 || strings.TrimSpace(parts[0]) == "" {
		return Line{}, errors.New("line must be name:unit-cents:quantity")
	}
	unit, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return Line{}, fmt.Errorf("parse unit cents: %w", err)
	}
	quantity, err := strconv.Atoi(parts[2])
	if err != nil {
		return Line{}, fmt.Errorf("parse quantity: %w", err)
	}
	line := Line{Name: strings.TrimSpace(parts[0]), UnitCents: unit, Quantity: quantity}
	if err := validateLine(line); err != nil {
		return Line{}, err
	}
	return line, nil
}
func validateLine(line Line) error {
	if strings.TrimSpace(line.Name) == "" {
		return errors.New("line name must not be empty")
	}
	if line.UnitCents < 1 || line.UnitCents > MaxUnitCents {
		return fmt.Errorf("unit cents must be between 1 and %d", MaxUnitCents)
	}
	if line.Quantity < 1 || line.Quantity > MaxQuantity {
		return fmt.Errorf("quantity must be between 1 and %d", MaxQuantity)
	}
	return nil
}
func NewDiscountRule(threshold, rate int64) (DiscountRule, error) {
	if threshold < 0 || rate < 0 || rate > 10_000 {
		return nil, errors.New("threshold must be nonnegative and rate between 0 and 10000 basis points")
	}
	return func(subtotal int64) int64 {
		if subtotal < threshold || rate == 0 {
			return 0
		}
		return subtotal * rate / 10_000
	}, nil
}
func QuoteLines(lines []Line, reference string, discount DiscountRule) (Quote, error) {
	if len(lines) == 0 || len(lines) > MaxLines {
		return Quote{}, fmt.Errorf("quote must have between 1 and %d lines", MaxLines)
	}
	if strings.TrimSpace(reference) == "" {
		return Quote{}, errors.New("quote reference must not be empty")
	}
	var subtotal int64
	for _, line := range lines {
		if err := validateLine(line); err != nil {
			return Quote{}, err
		}
		amount := line.UnitCents * int64(line.Quantity)
		if subtotal > math.MaxInt64-amount {
			return Quote{}, errors.New("subtotal overflows int64")
		}
		subtotal += amount
	}
	discountCents := int64(0)
	if discount != nil {
		discountCents = discount(subtotal)
	}
	if discountCents < 0 || discountCents > subtotal {
		return Quote{}, errors.New("discount must be between zero and subtotal")
	}
	return Quote{Reference: reference, Lines: append([]Line(nil), lines...), SubtotalCents: subtotal, DiscountCents: discountCents, TotalCents: subtotal - discountCents}, nil
}
func NewReferenceGenerator(prefix string, first int) (func() string, error) {
	if strings.TrimSpace(prefix) == "" || first < 1 {
		return nil, errors.New("prefix and positive starting number are required")
	}
	next := first
	return func() string { result := fmt.Sprintf("%s-%04d", prefix, next); next++; return result }, nil
}

func FormatQuote(q Quote) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Quote %s\n", q.Reference)
	for _, line := range q.Lines {
		fmt.Fprintf(&out, "%s: %d x %d = %d cents\n", line.Name, line.Quantity, line.UnitCents, line.UnitCents*int64(line.Quantity))
	}
	fmt.Fprintf(&out, "subtotal: %d cents\ndiscount: %d cents\ntotal: %d cents\n", q.SubtotalCents, q.DiscountCents, q.TotalCents)
	return out.String()
}
