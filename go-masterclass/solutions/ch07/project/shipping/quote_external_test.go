package shipping_test

import (
	"testing"

	"example.com/masterclass/shipping/shipping"
)

func TestPublicQuoteAPI(t *testing.T) {
	got, err := shipping.QuoteCents(800, shipping.Local)
	if err != nil {
		t.Fatal(err)
	}
	if got != 400 {
		t.Fatalf("quote = %d, want 400", got)
	}
}
