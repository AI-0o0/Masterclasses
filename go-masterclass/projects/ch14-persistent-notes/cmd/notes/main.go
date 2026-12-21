package main

import (
	"context"
	"example.com/masterclass/persistent-notes/internal/postgres"
	"os"
)

func main() {
	ctx := context.Background()
	if os.Getenv("DATABASE_URL") == "" {
		return
	}
	repository, err := postgres.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer repository.Close()
}
