package main

import (
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	registry := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "notes_http_requests_total", Help: "Completed HTTP requests."}, []string{"method", "route", "code"})
	registry.MustRegister(requests)
	requests.WithLabelValues("GET", "GET /health", "200").Inc()
	fmt.Printf("route=%s metrics_handler=%t\n", "GET /health", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}) != nil)
}
