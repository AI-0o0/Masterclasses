package main

import (
	"fmt"
	"slices"
)

func main() {
	batch := make([]string, 2, 4)
	batch[0], batch[1] = "PAY-1", "PAY-2"
	view := batch[:1]
	view = append(view, "PAY-3")
	fmt.Println("batch after shared append:", batch)
	fmt.Println("view:", view)

	isolated := slices.Clone(batch)
	isolated[0] = "PAY-9"
	fmt.Println("original first:", batch[0], "clone first:", isolated[0])

	copyTarget := make([]string, len(batch))
	count := copy(copyTarget, batch)
	fmt.Println("copied:", count, copyTarget)
}
