package main

import (
	"context"
	"fmt"
	"time"
)

func pollInventory(ctx context.Context, finished chan<- struct{}) {
	defer close(finished)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
			fmt.Println("inventory checked")
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go pollInventory(ctx, finished)
	cancel()
	<-finished
	fmt.Println("worker stopped")
}
