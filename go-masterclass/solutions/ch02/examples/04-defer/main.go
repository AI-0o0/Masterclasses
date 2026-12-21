package main

import "fmt"

func processBatch() {
	defer fmt.Println("release batch resources")
	defer fmt.Println("flush batch metrics")
	fmt.Println("process order batch")
}

func guarded(label string, work func()) {
	defer func() {
		if recover() != nil {
			fmt.Println(label, "recovered internal panic")
		}
	}()
	work()
}

func main() {
	processBatch()
	guarded("worker", func() { panic("unexpected invariant failure") })
	fmt.Println("worker process remains available")
}
