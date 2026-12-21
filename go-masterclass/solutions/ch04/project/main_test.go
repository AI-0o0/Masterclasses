package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunKeepsGoingAfterInvalidCommand(t *testing.T) {
	input := "add MUG-7 mug 1599 4\nadjust MUG-7 -4\nadjust MUG-7 -1\nshow MUG-7\nquit\n"
	var out, errOut bytes.Buffer
	if err := run(strings.NewReader(input), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "would make stock negative") {
		t.Fatalf("stderr=%q", errOut.String())
	}
	want := "added MUG-7\nstock MUG-7=0\nMUG-7 mug unit=1599 cents stock=0\nbye\n"
	if out.String() != want {
		t.Fatalf("output=%q want=%q", out.String(), want)
	}
}
func TestListIsStable(t *testing.T) {
	input := "add Z-2 box 100 1\nadd A-1 pen 50 2\nlist\n"
	var out, errOut bytes.Buffer
	if err := run(strings.NewReader(input), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	listOutput := strings.SplitN(out.String(), "added A-1\n", 2)[1]
	if strings.Index(listOutput, "A-1") > strings.Index(listOutput, "Z-2") {
		t.Fatalf("list not sorted: %s", listOutput)
	}
}
