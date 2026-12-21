package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunFromStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(nil, strings.NewReader("Pay café PAY"), &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	want := "WORD COUNT\npay 2\ncafé 1\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}
func TestRunTopAndMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"-top", "1"}, strings.NewReader("beta alpha beta alpha"), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if out.String() != "WORD COUNT\nalpha 2\n" {
		t.Fatalf("output = %q", out.String())
	}
	if err := run([]string{"/missing/customer-orders.txt"}, strings.NewReader(""), &out, &errOut); err == nil {
		t.Fatal("expected missing file error")
	}
}
