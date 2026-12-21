package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/semaphore"
)

func main() {
	capacity := semaphore.NewWeighted(5)
	ctx := context.Background()
	if err := capacity.Acquire(ctx, 3); err != nil {
		panic(err)
	}
	fmt.Println("reserved units: 3 of 5")
	capacity.Release(3)
	fmt.Println("capacity released")
}
