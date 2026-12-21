package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunQuote(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run([]string{"-discount-threshold", "3000", "-discount-bps", "500", "coffee:1299:3"}, &out, &errOut)
	if err != nil {
		t.Fatalf("run: %v (%s)", err, errOut.String())
	}
	for _, want := range []string{"subtotal: 3897 cents", "discount: 194 cents", "total: 3703 cents"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q", want)
		}
	}
}
func TestRunRejectsInvalidInput(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"coffee:1299:0"}, &out, &errOut); err == nil {
		t.Fatal("expected error")
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected output: %s", out.String())
	}
}
