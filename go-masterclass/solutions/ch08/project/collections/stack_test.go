package collections

import "testing"

func TestStackZeroValueAndLIFO(t *testing.T) {
	var stack Stack[string]
	if _, ok := stack.Pop(); ok {
		t.Fatal("empty stack reported a value")
	}
	stack.Push("first")
	stack.Push("second")
	if stack.Len() != 2 {
		t.Fatalf("Len = %d, want 2", stack.Len())
	}
	value, ok := stack.Pop()
	if !ok || value != "second" {
		t.Fatalf("Pop = %q, %v", value, ok)
	}
	value, ok = stack.Pop()
	if !ok || value != "first" {
		t.Fatalf("Pop = %q, %v", value, ok)
	}
	if stack.Len() != 0 {
		t.Fatalf("Len = %d, want 0", stack.Len())
	}
}

func TestMin(t *testing.T) {
	if got := Min(7, 3); got != 3 {
		t.Fatalf("Min = %d, want 3", got)
	}
	if got := Min("EUR", "USD"); got != "EUR" {
		t.Fatalf("Min = %s, want EUR", got)
	}
}
