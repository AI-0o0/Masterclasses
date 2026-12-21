package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Go:", runtime.Version())
	fmt.Println("OS:", runtime.GOOS)
	fmt.Println("Architecture:", runtime.GOARCH)
}
