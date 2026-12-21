package main

import (
	"errors"
	"fmt"
	"strings"
)

type Config struct{ Address, DatabaseURL string }

func loadConfig(getenv func(string) string) (Config, error) {
	address := strings.TrimSpace(getenv("HTTP_ADDR"))
	if address == "" {
		address = ":8080"
	}
	databaseURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return Config{Address: address, DatabaseURL: databaseURL}, nil
}

func main() {
	config, err := loadConfig(func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://notes:local@localhost/notes"
		}
		return ""
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("address=%s database_configured=%t\n", config.Address, config.DatabaseURL != "")
}
