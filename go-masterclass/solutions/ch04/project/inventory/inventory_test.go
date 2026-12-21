package inventory

import "testing"

func TestNewItemValidation(t *testing.T) {
	tests := []struct {
		name    string
		price   int64
		qty     int
		wantErr bool
	}{{name: "valid", price: 125, qty: 20}, {name: "zero price", price: 0, qty: 1, wantErr: true}, {name: "negative stock", price: 10, qty: -1, wantErr: true}, {name: "blank name", price: 10, qty: 1, wantErr: true}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := tt.name
			if tt.name == "blank name" {
				name = " "
			}
			_, err := NewItem("PEN-3", name, tt.price, tt.qty)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v wantErr=%t", err, tt.wantErr)
			}
		})
	}
}
func TestCatalogDuplicateAndAdjustment(t *testing.T) {
	var catalog Catalog
	item, err := NewItem("MUG-7", "mug", 1599, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.Add(item); err != nil {
		t.Fatal(err)
	}
	if err := catalog.Add(item); err == nil {
		t.Fatal("expected duplicate error")
	}
	got, err := catalog.Adjust("MUG-7", -4)
	if err != nil {
		t.Fatal(err)
	}
	if got.Quantity != 0 {
		t.Fatalf("quantity=%d", got.Quantity)
	}
	if _, err := catalog.Adjust("MUG-7", -1); err == nil {
		t.Fatal("expected negative-stock error")
	}
	after, _ := catalog.Get("MUG-7")
	if after.Quantity != 0 {
		t.Fatalf("failed adjustment changed stock: %d", after.Quantity)
	}
}
func TestListSortedAndSnapshotIndependent(t *testing.T) {
	var catalog Catalog
	for _, sku := range []string{"Z-2", "A-1"} {
		item, err := NewItem(sku, "item", 100, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := catalog.Add(item); err != nil {
			t.Fatal(err)
		}
	}
	rows := catalog.List()
	if rows[0].SKU != "A-1" {
		t.Fatalf("rows not sorted: %+v", rows)
	}
	rows[0].Quantity = 99
	stored, _ := catalog.Get("A-1")
	if stored.Quantity != 1 {
		t.Fatal("snapshot mutated catalog")
	}
}
