package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("no build metadata")
		return
	}
	fmt.Println("module:", info.Main.Path)
	for _, dependency := range info.Deps {
		if dependency.Path == "example.com/rates" {
			fmt.Println("rates version:", dependency.Version)
		}
	}
}
