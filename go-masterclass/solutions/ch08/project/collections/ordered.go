package collections

import "cmp"

func Min[T cmp.Ordered](left, right T) T {
	if left < right {
		return left
	}
	return right
}
