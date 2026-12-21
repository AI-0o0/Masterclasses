package main

import (
	"errors"
	"fmt"
	"strings"
)

type Catalog struct {
	items map[string]string
}

func NewCatalog() *Catalog {
	return &Catalog{items: make(map[string]string)}
}

func (catalog *Catalog) Add(sku, name string) error {
	if catalog == nil {
		return errors.New("catalog is nil")
	}
	sku = strings.TrimSpace(sku)
	name = strings.TrimSpace(name)
	if sku == "" || name == "" {
		return errors.New("sku and name are required")
	}
	if catalog.items == nil {
		catalog.items = make(map[string]string)
	}
	catalog.items[sku] = name
	return nil
}

func main() {
	var catalog Catalog
	if err := catalog.Add("MUG-7", "travel mug"); err != nil {
		fmt.Println("add:", err)
		return
	}
	fmt.Println(catalog.items["MUG-7"])
}
