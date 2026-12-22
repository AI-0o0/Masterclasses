package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.WriteFile("build-info.txt", []byte("pipeline=go\n"), 0600); err != nil {
		panic(err)
	}
	info, err := os.ReadFile("build-info.txt")
	if err != nil {
		panic(err)
	}
	fmt.Printf("artifact_bytes=%d\n", len(info))
}
