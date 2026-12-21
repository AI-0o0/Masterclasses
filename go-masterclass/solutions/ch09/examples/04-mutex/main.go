package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var balanceCents int64
	var workers sync.WaitGroup
	for index := 0; index < 100; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			mu.Lock()
			balanceCents += 25
			mu.Unlock()
		}()
	}
	workers.Wait()
	fmt.Println(balanceCents)
}
