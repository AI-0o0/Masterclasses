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

func TestParseCents(t *testing.T) {
	tests := []struct {
		name, input string
		want        int64
		wantErr     bool
	}{
		{name: "valid", input: "425", want: 425},
		{name: "zero", input: "0", want: 0},
		{name: "negative", input: "-1", wantErr: true},
		{name: "text", input: "four", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCents(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("parseCents(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
