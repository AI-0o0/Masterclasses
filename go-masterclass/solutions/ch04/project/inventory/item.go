package inventory

import (
	"errors"
	"math"
	"strings"
)

type Item struct {
	sku       string
	name      string
	unitCents int64
	quantity  int
}
type Snapshot struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	UnitCents int64  `json:"unit_cents"`
	Quantity  int    `json:"quantity"`
}

func NewItem(sku, name string, unitCents int64, quantity int) (Item, error) {
	sku = strings.TrimSpace(sku)
	name = strings.TrimSpace(name)
	if sku == "" {
		return Item{}, errors.New("sku is required")
	}
	if name == "" {
		return Item{}, errors.New("name is required")
	}
	if unitCents <= 0 {
		return Item{}, errors.New("unit price must be positive")
	}
	if quantity < 0 {
		return Item{}, errors.New("quantity cannot be negative")
	}
	return Item{sku: sku, name: name, unitCents: unitCents, quantity: quantity}, nil
}
func (item Item) Snapshot() Snapshot {
	return Snapshot{SKU: item.sku, Name: item.name, UnitCents: item.unitCents, Quantity: item.quantity}
}
func (item Item) LineValueCents() (int64, error) {
	if item.quantity < 0 || item.unitCents < 0 {
		return 0, errors.New("item has invalid value")
	}
	if item.quantity != 0 && item.unitCents > math.MaxInt64/int64(item.quantity) {
		return 0, errors.New("line value overflows int64")
	}
	return item.unitCents * int64(item.quantity), nil
}
