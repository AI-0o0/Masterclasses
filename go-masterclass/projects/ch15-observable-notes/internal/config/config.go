package config

import "log/slog"

type Config struct {
	Address string
	DatabaseURL string
	LogLevel slog.Level
}

func Load() (Config, error) {
	// TODO: parse and validate HTTP_ADDR, DATABASE_URL, and LOG_LEVEL once.
	return Config{Address: ":8080", LogLevel: slog.LevelInfo}, nil
}
