package wordfreq

import (
	"strings"
	"testing"
)

func TestCountAndSortUnicode(t *testing.T) {
	counts := make(map[string]int)
	if err := AddReader(strings.NewReader("Pay café PAY"), counts); err != nil {
		t.Fatal(err)
	}
	rows, err := SortedResults(counts, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{{Word: "pay", Count: 2}, {Word: "café", Count: 1}}
	if len(rows) != len(want) {
		t.Fatalf("rows=%+v", rows)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], want[i])
		}
	}
}
func TestTieSortAndTop(t *testing.T) {
	counts := map[string]int{"gamma": 1, "beta": 2, "alpha": 2}
	rows, err := SortedResults(counts, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []Result{{Word: "alpha", Count: 2}, {Word: "beta", Count: 2}}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], want[i])
		}
	}
}
func TestEmptyInputAndNilMap(t *testing.T) {
	counts := make(map[string]int)
	if err := AddReader(strings.NewReader("  !!!"), counts); err != nil {
		t.Fatal(err)
	}
	rows, err := SortedResults(counts, 0)
	if err != nil || len(rows) != 0 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	if err := AddReader(strings.NewReader("x"), nil); err == nil {
		t.Fatal("expected nil map error")
	}
}
func TestLongTokenRejected(t *testing.T) {
	counts := make(map[string]int)
	if err := AddReader(strings.NewReader(strings.Repeat("a", MaxTokenBytes+1)), counts); err == nil {
		t.Fatal("expected long token error")
	}
}
func TestNegativeTopRejected(t *testing.T) {
	if _, err := SortedResults(nil, -1); err == nil {
		t.Fatal("expected negative top error")
	}
}
func TestFormat(t *testing.T) {
	if got := Format([]Result{{Word: "pay", Count: 2}}); got != "WORD COUNT\npay 2\n" {
		t.Fatalf("Format() = %q", got)
	}
}
