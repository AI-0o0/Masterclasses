package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type request struct {
	Email string `json:"email"`
}

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input request
		if err := decoder.Decode(&input); err != nil || !strings.Contains(input.Email, "@") {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	fmt.Printf("strict_json_handler=%t body_limit=1024\n", handler != nil)
}
