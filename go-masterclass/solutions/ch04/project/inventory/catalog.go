package inventory

import (
	"errors"
	"fmt"
	"slices"
)

type Catalog struct{ items map[string]Item }

func (catalog *Catalog) Add(item Item) error {
	if catalog == nil {
		return errors.New("catalog is nil")
	}
	if catalog.items == nil {
		catalog.items = make(map[string]Item)
	}
	if _, exists := catalog.items[item.sku]; exists {
		return fmt.Errorf("sku %q already exists", item.sku)
	}
	catalog.items[item.sku] = item
	return nil
}
func (catalog *Catalog) Get(sku string) (Snapshot, bool) {
	if catalog == nil {
		return Snapshot{}, false
	}
	item, ok := catalog.items[sku]
	if !ok {
		return Snapshot{}, false
	}
	return item.Snapshot(), true
}
func (catalog *Catalog) Adjust(sku string, delta int) (Snapshot, error) {
	if catalog == nil {
		return Snapshot{}, errors.New("catalog is nil")
	}
	item, ok := catalog.items[sku]
	if !ok {
		return Snapshot{}, fmt.Errorf("sku %q not found", sku)
	}
	if delta < -item.quantity {
		return Snapshot{}, errors.New("adjustment would make stock negative")
	}
	maxInt := int(^uint(0) >> 1)
	if delta > 0 && item.quantity > maxInt-delta {
		return Snapshot{}, errors.New("quantity overflows int")
	}
	item.quantity += delta
	catalog.items[sku] = item
	return item.Snapshot(), nil
}
func (catalog *Catalog) List() []Snapshot {
	rows := make([]Snapshot, 0)
	if catalog == nil {
		return rows
	}
	for _, item := range catalog.items {
		rows = append(rows, item.Snapshot())
	}
	slices.SortFunc(rows, func(a, b Snapshot) int {
		if a.SKU < b.SKU {
			return -1
		}
		if a.SKU > b.SKU {
			return 1
		}
		return 0
	})
	return rows
}
