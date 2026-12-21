package main

import (
	"context"
	"fmt"
	"time"
)

func retry(ctx context.Context, attempts int, operation func() error) error {
	delay := 10 * time.Millisecond
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := operation(); err == nil {
			return nil
		} else if attempt == attempts {
			return err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}
		if delay < 40*time.Millisecond {
			delay *= 2
		}
	}
	return nil
}

func main() {
	attempts := 0
	err := retry(context.Background(), 3, func() error {
		attempts++
		if attempts < 3 {
			return fmt.Errorf("temporary inventory failure")
		}
		return nil
	})
	fmt.Println("attempts:", attempts, "error:", err)
}
