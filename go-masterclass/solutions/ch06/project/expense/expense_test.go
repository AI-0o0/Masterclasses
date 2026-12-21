package expense

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestValidateJoinsIndependentProblems(t *testing.T) {
	err := (Expense{AmountCents: 0}).Validate()
	if !errors.Is(err, ErrInvalidExpense) {
		t.Fatalf("missing sentinel: %v", err)
	}
	var fieldErr *ValidationError
	if !errors.As(err, &fieldErr) {
		t.Fatalf("missing ValidationError: %v", err)
	}
	if fieldErr.Field == "" {
		t.Fatal("empty field detail")
	}
}
func TestAddDoesNotChangeInputOnFailure(t *testing.T) {
	initial := []Expense{{Category: "food", AmountCents: 500, Description: "lunch"}}
	got, err := Add(initial, Expense{Category: "", AmountCents: 0})
	if err == nil || got != nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
	if initial[0].Category != "food" {
		t.Fatal("input was mutated")
	}
}
func TestTotalOverflow(t *testing.T) {
	_, err := Total([]Expense{{Category: "x", AmountCents: math.MaxInt64, Description: "one"}, {Category: "x", AmountCents: 1, Description: "two"}})
	if err == nil {
		t.Fatal("expected overflow")
	}
}
func TestSaveLoadRoundTripAndWrappedFileError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.csv")
	items := []Expense{{Category: "travel", AmountCents: 2500, Description: "train"}, {Category: "food", AmountCents: 875, Description: "lunch, client"}}
	if err := Save(path, items); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(items) || got[1] != items[1] {
		t.Fatalf("got=%+v", got)
	}
	_, err = Load(filepath.Join(t.TempDir(), "missing.csv"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected wrapped not-exist, got %v", err)
	}
}
func TestLoadPreservesParseError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.csv")
	if err := os.WriteFile(path, []byte("category,amount_cents,description\ntravel,not-cents,train\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	var numberErr *strconv.NumError
	if !errors.As(err, &numberErr) {
		t.Fatalf("parse cause not preserved: %v", err)
	}
	if !strings.Contains(err.Error(), "record 2") {
		t.Fatalf("missing record context: %v", err)
	}
}
