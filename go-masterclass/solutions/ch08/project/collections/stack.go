package collections

type Stack[T any] struct {
	items []T
}

func (stack *Stack[T]) Push(value T) { stack.items = append(stack.items, value) }

func (stack *Stack[T]) Pop() (T, bool) {
	if len(stack.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(stack.items) - 1
	value := stack.items[last]
	var zero T
	stack.items[last] = zero
	stack.items = stack.items[:last]
	return value, true
}

func (stack Stack[T]) Len() int { return len(stack.items) }
