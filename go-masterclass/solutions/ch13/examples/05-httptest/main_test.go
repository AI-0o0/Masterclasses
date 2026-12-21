package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func noteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"id": r.PathValue("id"), "title": "Quarterly close"})
}

func TestNoteRoute(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/notes/{id}", noteHandler)
	server := httptest.NewServer(mux)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/v1/notes/n-41")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var result map[string]string
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || result["id"] != "n-41" {
		t.Fatalf("response = %d %#v", response.StatusCode, result)
	}
}
