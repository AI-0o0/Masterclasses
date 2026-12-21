package main

import (
	"errors"
	"strconv"
	"testing"
)

var errInvalidCents = errors.New("invalid cents")

func parseCents(input string) (int64, error) {
	value, err := strconv.ParseInt(input, 10, 64)
	if err != nil || value < 0 {
		return 0, errInvalidCents
	}
	return value, nil
}

func FuzzParseCents(f *testing.F) {
	for _, seed := range []string{"0", "125", "-1", "9223372036854775808"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		value, err := parseCents(input)
		if err != nil {
			return
		}
		canonical := strconv.FormatInt(value, 10)
		again, err := parseCents(canonical)
		if err != nil || again != value {
			t.Fatalf("canonical round trip failed for %q", input)
		}
	})
}
