package main

import (
	"fmt"
	"time"
)

func main() {
	ready := make(chan string, 1)
	go func() { time.Sleep(20 * time.Millisecond); ready <- "inventory response" }()
	select {
	case response := <-ready:
		fmt.Println(response)
	case <-time.After(time.Second):
		fmt.Println("inventory timed out")
	}
}
