package main

import "fmt"

const getNoteSQL = "SELECT id, title FROM notes WHERE id = $1"

func main() {
	requestedID := int64(41)
	fmt.Printf("query: %s; bound id: %d\n", getNoteSQL, requestedID)
}
