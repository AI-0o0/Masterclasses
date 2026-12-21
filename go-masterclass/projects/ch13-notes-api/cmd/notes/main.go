package main

import (
	"log"
	"net/http"

	"example.com/masterclass/notes/notes"
)

func main() { log.Fatal(http.ListenAndServe(":8080", notes.NewHandler())) }
