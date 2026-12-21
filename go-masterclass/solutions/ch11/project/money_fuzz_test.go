package currency

import "testing"

func FuzzParseRoundTrip(f *testing.F) {
	for _, seed := range []string{"0", "-0.01", "12.34", "92233720368547758.07", "1e3", " 1.00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		money, err := Parse(USD, input)
		if err != nil {
			return
		}
		roundTrip, err := Parse(USD, money.Format()[4:])
		if err != nil {
			t.Fatalf("formatted value did not parse: %v", err)
		}
		if roundTrip != money {
			t.Fatalf("round trip = %#v, want %#v", roundTrip, money)
		}
	})
}
