package currency

import "testing"

func FuzzParseRoundTrip(f *testing.F) {
	f.Add("12.34")
	f.Fuzz(func(t *testing.T, input string) {
		money, err := Parse(USD, input)
		if err != nil {
			return
		}
		again, err := Parse(USD, money.Format()[4:])
		if err != nil || again != money {
			t.Fatalf("round-trip failed: %v", err)
		}
	})
}
