package main

import (
	"testing"
	"time"
)

func TestReport(t *testing.T) {
	at := time.Date(2026, 2, 3, 10, 20, 30, 0, time.UTC)
	report, err := NewReport(" workstation ", "linux", "go1.23.0", at)
	if err != nil {
		t.Fatal(err)
	}
	want := "label: workstation\ntime: 2026-02-03T10:20:30Z\nos: linux\ngo: go1.23.0\n"
	if got := report.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
func TestInvalidLabel(t *testing.T) {
	for _, label := range []string{"", " ", "\t", "a\nb", "a\rb"} {
		t.Run(label, func(t *testing.T) {
			if _, err := NewReport(label, "linux", "go1.23.0", time.Time{}); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
