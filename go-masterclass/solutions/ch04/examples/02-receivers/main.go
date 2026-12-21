package main

import "fmt"

type Stock struct {
	SKU      string
	Quantity int
}

func (stock Stock) Label() string {
	return fmt.Sprintf("%s: %d available", stock.SKU, stock.Quantity)
}

func (stock *Stock) Adjust(delta int) error {
	if stock == nil {
		return fmt.Errorf("stock is nil")
	}
	if stock.Quantity+delta < 0 {
		return fmt.Errorf("adjustment would make stock negative")
	}
	stock.Quantity += delta
	return nil
}

func main() {
	stock := Stock{SKU: "BOX-9", Quantity: 4}
	fmt.Println(stock.Label())
	if err := stock.Adjust(3); err != nil {
		fmt.Println("adjust:", err)
		return
	}
	fmt.Println(stock.Label())
}
