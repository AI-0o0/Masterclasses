package main

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

func main() {
	group, ctx := errgroup.WithContext(context.Background())
	results := make(chan string, 3)
	for _, account := range []string{"acct-19", "acct-23", "acct-31"} {
		account := account
		group.Go(func() error {
			select {
			case results <- "loaded " + account:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	if err := group.Wait(); err != nil {
		panic(err)
	}
	close(results)
	count := 0
	for result := range results {
		fmt.Println(result)
		count++
	}
	fmt.Println("accounts loaded:", count)
}
