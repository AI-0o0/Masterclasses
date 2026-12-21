package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	deadline, ok := ctx.Deadline()
	fmt.Println("deadline configured:", ok && time.Until(deadline) > 0)
}
