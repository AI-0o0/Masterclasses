package collections

type Set[T comparable] struct{ items map[T]struct{} }

func (set *Set[T]) Add(value T)                          { /* TODO: lazily initialize and insert */ }
func (set *Set[T]) Remove(value T)                       { /* TODO */ }
func (set Set[T]) Has(value T) bool                      { /* TODO */ return false }
func (set Set[T]) Len() int                              { /* TODO */ return 0 }
func (set Set[T]) Values() []T                           { /* TODO */ return nil }
func Union[T comparable](left, right Set[T]) Set[T]      { /* TODO */ return Set[T]{} }
func Difference[T comparable](left, right Set[T]) Set[T] { /* TODO */ return Set[T]{} }
