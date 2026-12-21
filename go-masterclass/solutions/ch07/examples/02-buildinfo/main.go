package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("build information unavailable")
		return
	}
	fmt.Println("module:", info.Main.Path)
	fmt.Println("go version:", info.GoVersion)
}
