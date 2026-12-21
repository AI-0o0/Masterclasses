package collections

import "testing"

type AccountID string

func TestSetZeroValueAndNamedType(t *testing.T) {
	var accounts Set[AccountID]
	accounts.Add("acct-1")
	accounts.Add("acct-1")
	if accounts.Len() != 1 || !accounts.Has("acct-1") {
		t.Fatalf("unexpected set: %#v", accounts.Values())
	}
	accounts.Remove("acct-1")
	if accounts.Has("acct-1") {
		t.Fatal("removed account remains")
	}
}

func TestUnionAndDifferenceDoNotMutateInputs(t *testing.T) {
	var left, right Set[string]
	left.Add("USD")
	left.Add("EUR")
	right.Add("EUR")
	right.Add("GBP")
	union := Union(left, right)
	difference := Difference(left, right)
	if union.Len() != 3 || !union.Has("USD") || !union.Has("EUR") || !union.Has("GBP") {
		t.Fatalf("bad union: %#v", union.Values())
	}
	if difference.Len() != 1 || !difference.Has("USD") {
		t.Fatalf("bad difference: %#v", difference.Values())
	}
	right.Add("JPY")
	if union.Has("JPY") || left.Len() != 2 {
		t.Fatal("result or input was unexpectedly aliased")
	}
}
