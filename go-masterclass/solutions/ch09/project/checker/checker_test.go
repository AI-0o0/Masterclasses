package checker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckPreservesInputOrderAndStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	urls := []string{server.URL + "/ok", server.URL + "/missing"}
	results, err := Check(context.Background(), urls, 2, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].URL != urls[0] || results[0].StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected results: %#v", results)
	}
	if results[1].URL != urls[1] || results[1].StatusCode != http.StatusNotFound || results[1].Err == nil {
		t.Fatalf("missing status not classified: %#v", results[1])
	}
}

func TestCheckBoundsConcurrency(t *testing.T) {
	var active, maximum atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := active.Add(1)
		for previous := maximum.Load(); current > previous && !maximum.CompareAndSwap(previous, current); previous = maximum.Load() {
		}
		defer active.Add(-1)
		time.Sleep(15 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	urls := make([]string, 8)
	for index := range urls {
		urls[index] = server.URL
	}
	if _, err := Check(context.Background(), urls, 2, server.Client()); err != nil {
		t.Fatal(err)
	}
	if got := maximum.Load(); got > 2 || got < 2 {
		t.Fatalf("maximum concurrency = %d, want 2", got)
	}
}

func TestCheckValidationAndCancellation(t *testing.T) {
	client := &http.Client{Timeout: time.Second}
	if _, err := Check(context.Background(), nil, 0, client); !errors.Is(err, ErrInvalidWorkerCount) {
		t.Fatalf("worker error = %v", err)
	}
	if _, err := Check(context.Background(), nil, 1, nil); !errors.Is(err, ErrNilClient) {
		t.Fatalf("client error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results, err := Check(ctx, []string{"http://127.0.0.1:1"}, 1, client)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %v", err)
	}
	if len(results) != 1 || !errors.Is(results[0].Err, context.Canceled) {
		t.Fatalf("cancellation result = %#v", results)
	}
}

func TestCheckReportsMalformedURL(t *testing.T) {
	results, err := Check(context.Background(), []string{"://bad"}, 1, &http.Client{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Err == nil {
		t.Fatalf("expected URL error, got %#v", results)
	}
}
