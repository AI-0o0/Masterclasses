package shipping

import (
	"errors"
	"math"
	"testing"
)

func TestQuoteCents(t *testing.T) {
	tests := []struct {
		name           string
		grams          int64
		service        Service
		want           int64
		wantErr        error
		invalidService bool
	}{
		{name: "local", grams: 800, service: Local, want: 400},
		{name: "express", grams: 100, service: Express, want: 540},
		{name: "rounds up", grams: 101, service: Local, want: 250},
		{name: "weight required", grams: 0, service: Local, wantErr: ErrInvalidWeight},
		{name: "unknown service", grams: 100, service: "overnight", invalidService: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := QuoteCents(tt.grams, tt.service)
			if tt.invalidService {
				if err == nil {
					t.Fatal("expected unknown-service error")
				}
				return
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("quote = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestQuoteAtMaximumWeight(t *testing.T) {
	got, err := QuoteCents(math.MaxInt64, Express)
	if err != nil {
		t.Fatal(err)
	}
	if got <= 0 {
		t.Fatalf("quote = %d, want positive result", got)
	}
}
