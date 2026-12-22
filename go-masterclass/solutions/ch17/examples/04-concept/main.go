package main

import "fmt"

type Event struct{ ID, Type string }

func publishPending(events []Event, send func(Event) error) []Event {
	for len(events) > 0 {
		if err := send(events[0]); err != nil {
			return events
		}
		events = events[1:]
	}
	return events
}
func main() {
	remaining := publishPending([]Event{{ID: "evt-42", Type: "note.created"}}, func(Event) error { return fmt.Errorf("broker unavailable") })
	fmt.Printf("pending_after_failure=%d\n", len(remaining))
}
