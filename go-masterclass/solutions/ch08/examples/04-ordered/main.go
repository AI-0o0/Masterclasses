package main

import (
	"cmp"
	"fmt"
)

func Min[T cmp.Ordered](left, right T) T {
	if left < right {
		return left
	}
	return right
}

func main() {
	fmt.Println(Min(1875, 1420))
	fmt.Println(Min("EUR", "USD"))
}
