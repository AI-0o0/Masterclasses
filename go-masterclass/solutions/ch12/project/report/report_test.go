package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestGenerateAndRenderGolden(t *testing.T) {
	input, err := os.ReadFile("testdata/input.csv")
	if err != nil {
		t.Fatal(err)
	}
	summary, err := Generate(bytes.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if summary.Rows != 3 || summary.TotalCents != 1975 || summary.ByService["ledger"] != 1475 || summary.ByService["auth"] != 500 {
		t.Fatalf("summary = %#v", summary)
	}
	output, err := Render("text", summary)
	if err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile("testdata/summary.golden")
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != string(golden) {
		t.Fatalf("report mismatch\ngot:\n%s\nwant:\n%s", output, golden)
	}
}

func TestGenerateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name, input string
		want        error
	}{
		{name: "header", input: "day,service,amount_cents\n", want: ErrInvalidHeader},
		{name: "date", input: "date,service,amount_cents\nno-date,ledger,4\n", want: ErrInvalidRow},
		{name: "service", input: "date,service,amount_cents\n2026-01-01T00:00:00Z,ledger/x,4\n", want: ErrInvalidRow},
		{name: "amount", input: "date,service,amount_cents\n2026-01-01T00:00:00Z,ledger,4.5\n", want: ErrInvalidRow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Generate(strings.NewReader(tt.input))
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGenerateDetectsOverflowAndSupportsEmpty(t *testing.T) {
	input := "date,service,amount_cents\n2026-01-01T00:00:00Z,ledger,9223372036854775807\n2026-01-02T00:00:00Z,ledger,1\n"
	if _, err := Generate(strings.NewReader(input)); !errors.Is(err, ErrOverflow) {
		t.Fatalf("overflow error = %v", err)
	}
	empty, err := Generate(strings.NewReader(""))
	if err != nil || empty.Rows != 0 {
		t.Fatalf("empty result = %#v, %v", empty, err)
	}
}

func TestRenderJSONAndFormatValidation(t *testing.T) {
	summary, err := Generate(strings.NewReader("date,service,amount_cents\n2026-01-01T00:00:00Z,ledger,42\n"))
	if err != nil {
		t.Fatal(err)
	}
	output, err := Render("json", summary)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(output, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["total_cents"] != float64(42) {
		t.Fatalf("JSON report = %s", output)
	}
	if _, err := Render("xml", summary); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("format error = %v", err)
	}
}
