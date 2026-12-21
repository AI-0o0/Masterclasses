package main

import "fmt"

func runBoundary(work func()) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Println("request failed safely")
		}
	}()
	work()
}

func main() {
	runBoundary(func() { panic("internal invariant") })
	fmt.Println("next request can run")
}
