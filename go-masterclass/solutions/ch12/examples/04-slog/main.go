package main

import (
	"bytes"
	"flag"
	"fmt"
	"log/slog"
)

func main() {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	service := flags.String("service", "ledger", "service name")
	if err := flags.Parse([]string{"-service", "ledger"}); err != nil {
		panic(err)
	}
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return attr
	}}))
	logger.Info("request accepted", "request_id", "req-81", "amount_cents", 900, "service", *service)
	fmt.Print(output.String())
}
