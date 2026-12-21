package main

import (
	"fmt"
	"time"
)

func main() {
	instant, err := time.Parse(time.RFC3339, "2026-01-15T12:00:00Z")
	if err != nil {
		panic(err)
	}
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	fmt.Println(instant.In(newYork).Format("2006-01-02 15:04 MST"))
	captured := time.Now()
	withoutMonotonic := captured.Round(0)
	fmt.Println("same instant:", captured.Equal(withoutMonotonic))
	fmt.Println("same representation:", captured == withoutMonotonic)
}
