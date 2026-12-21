package currency

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mustMoney(t *testing.T, currency Currency, minor int64) Money {
	t.Helper()
	money, err := NewMoney(currency, minor)
	if err != nil {
		t.Fatal(err)
	}
	return money
}

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		input    string
		want     int64
		wantErr  error
	}{
		{name: "USD cents", currency: USD, input: "12.34", want: 1234},
		{name: "EUR negative", currency: EUR, input: "-0.25", want: -25},
		{name: "JPY scale zero", currency: JPY, input: "1200", want: 1200},
		{name: "pad fraction", currency: USD, input: "2.5", want: 250},
		{name: "excess fraction", currency: USD, input: "1.005", wantErr: ErrInvalidAmount},
		{name: "JPY decimal rejected", currency: JPY, input: "1.0", wantErr: ErrInvalidAmount},
		{name: "whitespace rejected", currency: USD, input: " 1.00", wantErr: ErrInvalidAmount},
		{name: "unknown currency", currency: "ABC", input: "1.00", wantErr: ErrUnknownCurrency},
		{name: "positive overflow", currency: USD, input: "92233720368547758.08", wantErr: ErrOverflow},
		{name: "negative minimum", currency: USD, input: "-92233720368547758.08", want: -1 << 63},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.currency, tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.MinorUnits() != tt.want {
				t.Fatalf("minor units = %d, want %d", got.MinorUnits(), tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	got, err := Add(mustMoney(t, USD, 250), mustMoney(t, USD, 75))
	if err != nil || got.MinorUnits() != 325 {
		t.Fatalf("Add = %#v, %v", got, err)
	}
	if _, err := Add(mustMoney(t, USD, 100), mustMoney(t, EUR, 100)); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("currency error = %v", err)
	}
	if _, err := Add(mustMoney(t, USD, int64(^uint64(0)>>1)), mustMoney(t, USD, 1)); !errors.Is(err, ErrOverflow) {
		t.Fatalf("overflow error = %v", err)
	}
}

func TestTaxUsesRoundHalfToEven(t *testing.T) {
	cases := []struct{ minor, want int64 }{{1, 0}, {3, 2}, {-3, -2}}
	for _, tt := range cases {
		got, err := Tax(mustMoney(t, USD, tt.minor), 5000)
		if err != nil {
			t.Fatal(err)
		}
		if got.MinorUnits() != tt.want {
			t.Errorf("Tax(%d) = %d, want %d", tt.minor, got.MinorUnits(), tt.want)
		}
	}
	if _, err := Tax(mustMoney(t, USD, 100), -1); !errors.Is(err, ErrInvalidRate) {
		t.Fatalf("rate error = %v", err)
	}
}

func TestFormatAndReportGolden(t *testing.T) {
	minimum := mustMoney(t, USD, -1<<63)
	if got, want := minimum.Format(), "USD -92233720368547758.08"; got != want {
		t.Fatalf("Format = %q, want %q", got, want)
	}
	values := []Money{mustMoney(t, USD, 1234), mustMoney(t, JPY, 1200), mustMoney(t, EUR, 900)}
	path := filepath.Join("testdata", "report.golden")
	got := Report(values)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("report mismatch\n got: %q\nwant: %q", got, want)
	}
}
