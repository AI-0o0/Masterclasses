package main

import "fmt"

func Map[T, U any](values []T, transform func(T) U) []U {
	result := make([]U, len(values))
	for index, value := range values {
		result[index] = transform(value)
	}
	return result
}

func main() {
	cents := Map([]int{12, 25, 80}, func(dollars int) int { return dollars * 100 })
	fmt.Println(cents)
}
