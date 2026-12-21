package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var initialized sync.Once
	var processed atomic.Int64
	var workers sync.WaitGroup
	for index := 0; index < 100; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			initialized.Do(func() { fmt.Println("consumer ready") })
			processed.Add(1)
		}()
	}
	workers.Wait()
	fmt.Println("processed:", processed.Load())
}
