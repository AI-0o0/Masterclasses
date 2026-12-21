package pricing

import "testing"

func TestParseLine(t *testing.T) {
	tests := []struct {
		name, input string
		want        Line
		wantErr     bool
	}{
		{name: "valid", input: "coffee:1299:3", want: Line{Name: "coffee", UnitCents: 1299, Quantity: 3}},
		{name: "bad price", input: "coffee:no:3", wantErr: true}, {name: "zero quantity", input: "coffee:100:0", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLine(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v", err)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("got %+v want %+v", got, tt.want)
			}
		})
	}
}
func TestQuoteDiscount(t *testing.T) {
	rule, err := NewDiscountRule(3000, 500)
	if err != nil {
		t.Fatal(err)
	}
	got, err := QuoteLines([]Line{{Name: "coffee", UnitCents: 1299, Quantity: 3}}, "QUOTE-1", rule)
	if err != nil {
		t.Fatal(err)
	}
	if got.SubtotalCents != 3897 || got.DiscountCents != 194 || got.TotalCents != 3703 {
		t.Fatalf("unexpected quote: %+v", got)
	}
}
func TestReferenceGenerator(t *testing.T) {
	issue, err := NewReferenceGenerator("Q", 7)
	if err != nil {
		t.Fatal(err)
	}
	if got := issue(); got != "Q-0007" {
		t.Fatalf("got %s", got)
	}
	if got := issue(); got != "Q-0008" {
		t.Fatalf("got %s", got)
	}
}
