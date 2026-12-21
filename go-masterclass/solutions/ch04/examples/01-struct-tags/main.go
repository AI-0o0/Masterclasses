package main

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	UnitCents int64  `json:"unit_cents"`
	InStock   int    `json:"in_stock"`
}

func main() {
	product := Product{SKU: "MUG-7", Name: "travel mug", UnitCents: 1599, InStock: 12}
	data, err := json.Marshal(product)
	if err != nil {
		fmt.Println("encode product:", err)
		return
	}
	fmt.Println(string(data))
}
