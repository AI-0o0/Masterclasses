package main

import (
	"fmt"
	"time"
)

func retryDelay(attempt int, base time.Duration) time.Duration {
	delay := base
	for i := 0; i < attempt; i++ {
		if delay >= 15*time.Second {
			return 30 * time.Second
		}
		delay *= 2
	}
	return delay
}
func main() {
	fmt.Printf("attempt_3=%s attempt_10=%s\n", retryDelay(3, 100*time.Millisecond), retryDelay(10, 100*time.Millisecond))
}
