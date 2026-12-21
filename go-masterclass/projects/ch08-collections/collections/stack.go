package collections

type Stack[T any] struct{ items []T }

func (stack *Stack[T]) Push(value T)   { /* TODO */ }
func (stack *Stack[T]) Pop() (T, bool) { /* TODO */ var zero T; return zero, false }
func (stack Stack[T]) Len() int        { /* TODO */ return 0 }
