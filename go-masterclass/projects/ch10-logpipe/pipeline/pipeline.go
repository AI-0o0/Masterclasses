package pipeline

import (
	"context"
	"io"
)

type Summary struct {
	Total, Invalid     int
	ByService, ByLevel map[string]int
}

func Process(ctx context.Context, input io.Reader, workers, maxLineBytes int) (Summary, error) {
	// TODO: add a bounded producer/parser/aggregator pipeline supervised by errgroup.
	return Summary{}, nil
}
