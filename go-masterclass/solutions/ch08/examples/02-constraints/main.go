package main

import "fmt"

type Integer interface {
	~int | ~int64 | ~uint | ~uint64
}

func Sum[T Integer](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

type Cents int64

func main() {
	fmt.Println(Sum([]Cents{250, 375, 500}))
}
