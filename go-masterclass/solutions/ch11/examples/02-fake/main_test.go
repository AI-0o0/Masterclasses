package main

import (
	"context"
	"errors"
	"testing"
)

type inventory interface {
	Available(context.Context, string) (int, error)
}
type fakeInventory struct {
	quantity int
	err      error
}

func (fake fakeInventory) Available(context.Context, string) (int, error) {
	return fake.quantity, fake.err
}

func requireAvailable(t *testing.T, stock inventory, sku string, want int) {
	t.Helper()
	got, err := stock.Available(context.Background(), sku)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("available = %d, want %d", got, want)
	}
}

func canReserve(ctx context.Context, stock inventory, sku string, requested int) (bool, error) {
	available, err := stock.Available(ctx, sku)
	if err != nil {
		return false, err
	}
	return available >= requested, nil
}

func TestCanReserveWithFake(t *testing.T) {
	ok, err := canReserve(context.Background(), fakeInventory{quantity: 8}, "SKU-81", 3)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected reservation to be possible")
	}
	requireAvailable(t, fakeInventory{quantity: 8}, "SKU-81", 8)
	if _, err := canReserve(context.Background(), fakeInventory{err: errors.New("inventory offline")}, "SKU-81", 1); err == nil {
		t.Fatal("expected inventory error")
	}
}
