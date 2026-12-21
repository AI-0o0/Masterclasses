package main

import "fmt"

func shipmentEvents() <-chan string {
	events := make(chan string, 2)
	events <- "packed"
	events <- "dispatched"
	close(events)
	return events
}

func main() {
	for event := range shipmentEvents() {
		fmt.Println(event)
	}
}
