package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	shipments := []string{"SHP-18", "SHP-12", "SHP-31"}
	results := make(chan string, len(shipments))
	var workers sync.WaitGroup
	for _, reference := range shipments {
		workers.Add(1)
		go func(reference string) {
			defer workers.Done()
			results <- "checked " + reference
		}(reference)
	}
	workers.Wait()
	close(results)
	var checked []string
	for result := range results {
		checked = append(checked, result)
	}
	sort.Strings(checked)
	fmt.Println(checked)
}
