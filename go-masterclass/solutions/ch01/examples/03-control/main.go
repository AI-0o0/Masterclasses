package main

import "fmt"

type Item struct {
	Name string
	Cents int64
	Quantity int
}

func main() {
	items := []Item{{"notebook", 499, 2}, {"pen", 125, 3}, {"damaged mug", 800, -1}}
	var total int64
	for _, item := range items {
		if item.Quantity < 0 {
			fmt.Println("skip invalid quantity for", item.Name)
			continue
		}
		switch {
		case item.Quantity == 0:
			fmt.Println("skip zero quantity for", item.Name)
		case item.Cents <= 0:
			fmt.Println("skip invalid price for", item.Name)
		default:
			total += item.Cents * int64(item.Quantity)
		}
	}
	fmt.Println("total cents:", total)
}
