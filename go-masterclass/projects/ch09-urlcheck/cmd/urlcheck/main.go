package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	workers := flag.Int("workers", 4, "maximum concurrent requests")
	flag.Parse()
	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "workers must be positive")
		os.Exit(2)
	}
	fmt.Fprintln(os.Stderr, "TODO: connect command arguments to checker.Check")
}
