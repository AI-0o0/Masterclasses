package main

import (
	"context"
	"fmt"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	ctx, span := otel.Tracer("notes-api").Start(context.Background(), "notes.list")
	defer span.End()
	span.SetAttributes(attribute.Int("notes.limit", 25))
	fmt.Printf("span_started=%t operation=notes.list\n", ctx != nil)
}
