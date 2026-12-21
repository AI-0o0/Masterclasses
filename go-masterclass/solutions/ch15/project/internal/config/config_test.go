package config

import (
	"log/slog"
	"strings"
	"testing"
)

func TestParseDefaultsAndTrims(t *testing.T) {
	settings := map[string]string{"DATABASE_URL": " postgres://local/notes ", "HTTP_ADDR": " ", "LOG_LEVEL": " "}
	config, err := Parse(func(key string) string { return settings[key] })
	if err != nil {
		t.Fatal(err)
	}
	if config.Address != ":8080" || config.DatabaseURL != "postgres://local/notes" || config.LogLevel != slog.LevelInfo {
		t.Fatalf("unexpected config: %#v", config)
	}
}

func TestParseRejectsMissingURLWithoutEchoingSecret(t *testing.T) {
	secret := "postgres://user:password@db/notes"
	_, err := Parse(func(key string) string {
		if key == "DATABASE_URL" {
			return " "
		}
		return secret
	})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("error should be safe and non-nil: %v", err)
	}
}

func TestParseRejectsUnknownLevel(t *testing.T) {
	_, err := Parse(func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://local/notes"
		}
		if key == "LOG_LEVEL" {
			return "verbose"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected invalid log level")
	}
}
