package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAddListTotal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.csv")
	var out, errOut bytes.Buffer
	if err := run([]string{"add", path, "travel", "2500", "train"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"total", path}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "2500 cents\n") {
		t.Fatalf("output=%q", out.String())
	}
	out.Reset()
	if err := run([]string{"list", path}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "travel: 2500 cents — train") {
		t.Fatalf("list=%q", out.String())
	}
}
func TestRunInvalidExpenseDoesNotCreateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.csv")
	var out, errOut bytes.Buffer
	if err := run([]string{"add", path, "", "0", ""}, &out, &errOut); err == nil {
		t.Fatal("expected validation error")
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected output %q", out.String())
	}
}
