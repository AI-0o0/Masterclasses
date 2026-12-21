package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for request := 1; request <= 3; request++ {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Println("start request", request)
		}
	}
}
