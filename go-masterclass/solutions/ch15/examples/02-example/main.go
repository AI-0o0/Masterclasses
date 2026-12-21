package main

import (
	"context"
	"log/slog"
	"os"
)

type requestIDKey struct{}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx := context.WithValue(context.Background(), requestIDKey{}, "req-7f3a")
	logger.InfoContext(ctx, "note created", "request_id", ctx.Value(requestIDKey{}), "note_id", 42)
}
