package main

import "fmt"

type Set[T comparable] struct {
	items map[T]struct{}
}

func (set *Set[T]) Add(value T) {
	if set.items == nil {
		set.items = make(map[T]struct{})
	}
	set.items[value] = struct{}{}
}

func (set Set[T]) Has(value T) bool {
	_, ok := set.items[value]
	return ok
}

func main() {
	var currencies Set[string]
	currencies.Add("USD")
	fmt.Println(currencies.Has("USD"), currencies.Has("EUR"))
}
