package main

import "fmt"

func main() {
	regionCodes := [2]string{"US-1", "EU-1"}
	copiedCodes := regionCodes
	copiedCodes[0] = "US-2"
	var absent []string
	ready := make([]string, 2, 5)
	ready[0], ready[1] = "invoice-1", "invoice-2"
	window := ready[1:2]
	limited := ready[1:2:2]
	fmt.Println("array copy:", copiedCodes, "original:", regionCodes)
	fmt.Println("nil:", absent == nil, "len/cap:", len(absent), cap(absent))
	fmt.Println("ready len/cap:", len(ready), cap(ready))
	fmt.Println("window len/cap:", len(window), cap(window))
	fmt.Println("limited len/cap:", len(limited), cap(limited))
}
