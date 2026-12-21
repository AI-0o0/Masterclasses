package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Config struct {
	Address     string
	DatabaseURL string
	LogLevel    slog.Level
}

func Load() (Config, error) { return Parse(os.Getenv) }

func Parse(getenv func(string) string) (Config, error) {
	address := strings.TrimSpace(getenv("HTTP_ADDR"))
	if address == "" {
		address = ":8080"
	}
	databaseURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	levelName := strings.ToLower(strings.TrimSpace(getenv("LOG_LEVEL")))
	if levelName == "" {
		levelName = "info"
	}
	var level slog.Level
	switch levelName {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
	}
	return Config{Address: address, DatabaseURL: databaseURL, LogLevel: level}, nil
}
