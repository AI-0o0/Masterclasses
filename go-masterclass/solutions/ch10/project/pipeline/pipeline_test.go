package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestProcessCountsValidAndInvalidEvents(t *testing.T) {
	input := strings.Join([]string{
		"{\"timestamp\":\"2026-04-10T12:00:00Z\",\"service\":\"ledger\",\"level\":\"info\"}",
		"not-json",
		"{\"timestamp\":\"2026-04-10T12:01:00Z\",\"service\":\"ledger\",\"level\":\"error\",\"latency_ms\":81}",
		"{\"timestamp\":\"2026-04-10T12:02:00Z\",\"service\":\"auth\",\"level\":\"warn\"}",
	}, "\n")
	summary, err := Process(context.Background(), strings.NewReader(input), 3, 4096)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 4 || summary.Invalid != 1 {
		t.Fatalf("summary counts = %#v", summary)
	}
	if summary.ByService["ledger"] != 2 || summary.ByService["auth"] != 1 {
		t.Fatalf("service counts = %#v", summary.ByService)
	}
	if summary.ByLevel["error"] != 1 || summary.ByLevel["info"] != 1 || summary.ByLevel["warn"] != 1 {
		t.Fatalf("level counts = %#v", summary.ByLevel)
	}
}

func TestProcessRejectsInvalidLimits(t *testing.T) {
	if _, err := Process(context.Background(), strings.NewReader(""), 0, 1024); !errors.Is(err, ErrInvalidWorkers) {
		t.Fatalf("worker error = %v", err)
	}
	if _, err := Process(context.Background(), strings.NewReader(""), 1, 0); !errors.Is(err, ErrInvalidLineLimit) {
		t.Fatalf("line error = %v", err)
	}
}

func TestProcessReturnsScannerError(t *testing.T) {
	_, err := Process(context.Background(), strings.NewReader(strings.Repeat("x", 20)), 2, 8)
	if err == nil {
		t.Fatal("expected oversized line error")
	}
}

func TestProcessObservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Process(ctx, strings.NewReader(strings.Repeat("{}\n", 100)), 2, 1024)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want canceled", err)
	}
}
