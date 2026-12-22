package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct{ HTTPAddr, DatabaseURL, NATSURL, JWTSecret, WebhookKey string }

func Load() (Config, error) {
	c := Config{HTTPAddr: env("HTTP_ADDR", ":8080"), DatabaseURL: os.Getenv("DATABASE_URL"), NATSURL: env("NATS_URL", "nats://nats:4222"), JWTSecret: os.Getenv("JWT_SECRET"), WebhookKey: os.Getenv("WEBHOOK_ENCRYPTION_KEY")}
	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	if len(c.WebhookKey) < 32 {
		return Config{}, errors.New("WEBHOOK_ENCRYPTION_KEY must contain at least 32 bytes")
	}
	return c, nil
}
func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
