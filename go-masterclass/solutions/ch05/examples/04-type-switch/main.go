package main

import "fmt"

func describe(value any) string {
	switch typed := value.(type) {
	case string:
		return "text: " + typed
	case int64:
		return fmt.Sprintf("cents: %d", typed)
	case nil:
		return "no value"
	default:
		return fmt.Sprintf("unsupported %T", typed)
	}
}

func main() {
	var value any = int64(7200)
	cents, ok := value.(int64)
	fmt.Println("assertion:", cents, ok)
	fmt.Println(describe("invoice"))
	fmt.Println(describe(value))
	fmt.Println(describe(nil))
}
