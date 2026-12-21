package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	server := &http.Server{Addr: ":8080", Handler: http.NewServeMux(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	client := &http.Client{Timeout: 5 * time.Second}
	fmt.Println("server timeouts configured:", server.ReadHeaderTimeout, server.IdleTimeout)
	fmt.Println("client timeout:", client.Timeout)
}
