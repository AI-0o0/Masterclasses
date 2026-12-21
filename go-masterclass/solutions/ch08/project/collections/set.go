package collections

type Set[T comparable] struct {
	items map[T]struct{}
}

func (set *Set[T]) Add(value T) {
	if set.items == nil {
		set.items = make(map[T]struct{})
	}
	set.items[value] = struct{}{}
}

func (set *Set[T]) Remove(value T) { delete(set.items, value) }

func (set Set[T]) Has(value T) bool {
	_, ok := set.items[value]
	return ok
}

func (set Set[T]) Len() int { return len(set.items) }

func (set Set[T]) Values() []T {
	values := make([]T, 0, len(set.items))
	for value := range set.items {
		values = append(values, value)
	}
	return values
}

func Union[T comparable](left, right Set[T]) Set[T] {
	var result Set[T]
	for _, value := range left.Values() {
		result.Add(value)
	}
	for _, value := range right.Values() {
		result.Add(value)
	}
	return result
}

func Difference[T comparable](left, right Set[T]) Set[T] {
	var result Set[T]
	for _, value := range left.Values() {
		if !right.Has(value) {
			result.Add(value)
		}
	}
	return result
}
