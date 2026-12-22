package service

import (
	"context"
	"errors"
	"testing"

	"example.com/masterclass/refactored-notes/internal/adapter/memory"
	"example.com/masterclass/refactored-notes/internal/domain"
)

func TestIdempotentCreate(t *testing.T) {
	store := memory.New()
	service := New(store)
	first, err := service.Create(context.Background(), "request-1", "Quarterly close", "review checklist")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Create(context.Background(), "request-1", "Quarterly close", "review checklist")
	if err != nil || second.ID != first.ID {
		t.Fatalf("replay note=%+v err=%v", second, err)
	}
	if _, err := service.Create(context.Background(), "request-1", "Changed payload", "review checklist"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("mismatch error=%v", err)
	}
	wantFailure := errors.New("broker unavailable")
	if err := store.PublishPending(func(domain.Event) error { return wantFailure }); !errors.Is(err, wantFailure) {
		t.Fatalf("publish error=%v", err)
	}
	published := 0
	if err := store.PublishPending(func(domain.Event) error { published++; return nil }); err != nil {
		t.Fatal(err)
	}
	if published != 1 {
		t.Fatalf("published=%d, want one retained event", published)
	}
	if err := store.PublishPending(func(domain.Event) error { t.Fatal("already acknowledged event"); return nil }); err != nil {
		t.Fatal(err)
	}
}
