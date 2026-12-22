package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	"example.com/masterclass/report-service/internal/report"
)

func run() error {
	input := flag.String("input", "testdata/transactions.csv", "CSV input file")
	profile := flag.Bool("pprof", false, "enable private 127.0.0.1:6060 profiler while running")
	flag.Parse()
	if *profile {
		server := &http.Server{Addr: "127.0.0.1:6060", Handler: http.DefaultServeMux, ReadHeaderTimeout: 5 * time.Second}
		defer server.Close()
		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("profile listener: %v", err)
			}
		}()
	}
	file, err := os.Open(*input)
	if err != nil {
		return err
	}
	defer file.Close()
	transactions, err := report.Parse(file)
	if err != nil {
		return err
	}
	summary, err := report.Aggregate(transactions)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(summary)
}
func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
