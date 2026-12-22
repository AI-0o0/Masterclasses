package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	server := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	fmt.Printf("listener=%s bounded_timeouts=%t\n", server.Addr, server.ReadHeaderTimeout > 0 && server.IdleTimeout > 0)
}
