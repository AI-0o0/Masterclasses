package main

import (
	"flag"
	"fmt"
)

func main() {
	workers := flag.Int("workers", 4, "number of parser workers")
	flag.Parse()
	fmt.Printf("TODO: build JSONL pipeline with %d workers\n", *workers)
}
