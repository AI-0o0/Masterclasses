package main

import (
	"bytes"
	"testing"
)

func TestRunCard(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"simulate", "card", "10000"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	want := "card: amount=10000 cents fee=250 cents total=10250 cents\n"
	if out.String() != want {
		t.Fatalf("out=%q want=%q", out.String(), want)
	}
}
func TestRunRejectsBadMethodAndAmount(t *testing.T) {
	for _, args := range [][]string{{"simulate", "cash", "100"}, {"simulate", "bank", "x"}, {"simulate", "bank", "0"}} {
		var out, errOut bytes.Buffer
		if err := run(args, &out, &errOut); err == nil {
			t.Errorf("run(%v) expected error", args)
		}
		if out.Len() != 0 {
			t.Errorf("unexpected stdout: %s", out.String())
		}
	}
}
