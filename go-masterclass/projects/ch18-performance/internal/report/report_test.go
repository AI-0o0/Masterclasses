package report

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestParseAndEquivalence(t *testing.T) {
	transactions, err := Parse(strings.NewReader("account,currency,minor\nwallet-b,USD,500\nwallet-a,EUR,200\nwallet-b,USD,-125\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Summary{{Account: "wallet-a", Currency: "EUR", Total: 200}, {Account: "wallet-b", Currency: "USD", Total: 375}}
	for _, aggregate := range []func([]Transaction) ([]Summary, error){Slow, Aggregate} {
		got, err := aggregate(transactions)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	}
}

func TestMalformedAndOverflow(t *testing.T) {
	for _, input := range []string{"wrong,header,names\n", "account,currency,minor\na,USD,1.25\n", "account,currency,minor\na,USD\n"} {
		if _, err := Parse(strings.NewReader(input)); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
	for _, aggregate := range []func([]Transaction) ([]Summary, error){Slow, Aggregate} {
		if _, err := aggregate([]Transaction{{"a", "USD", math.MaxInt64}, {"a", "USD", 1}}); err == nil {
			t.Fatal("positive overflow accepted")
		}
		if _, err := aggregate([]Transaction{{"a", "USD", math.MinInt64}, {"a", "USD", -1}}); err == nil {
			t.Fatal("negative overflow accepted")
		}
	}
}
