package notes

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func testServer() *httptest.Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httptest.NewServer(NewHandler(logger))
}

func request(t *testing.T, client *http.Client, method, target, body string) (*http.Response, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	result := make(map[string]any)
	if response.StatusCode != http.StatusNoContent {
		var decoded any
		if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
			response.Body.Close()
			t.Fatal(err)
		}
		switch value := decoded.(type) {
		case map[string]any:
			result = value
		case []any:
			result["notes"] = value
		default:
			t.Fatalf("unexpected response JSON type %T", decoded)
		}
	}
	return response, result
}

func TestHealthAndCRUD(t *testing.T) {
	server := testServer()
	defer server.Close()
	response, result := request(t, server.Client(), http.MethodGet, server.URL+"/health", "")
	response.Body.Close()
	if response.StatusCode != http.StatusOK || result["status"] != "ok" {
		t.Fatalf("health = %d %#v", response.StatusCode, result)
	}
	if response.Header.Get("X-Request-ID") == "" {
		t.Fatal("request ID header missing")
	}

	response, created := request(t, server.Client(), http.MethodPost, server.URL+"/v1/notes", "{\"title\":\"Quarterly close\",\"body\":\"Review settlement file\"}")
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d body=%#v", response.StatusCode, created)
	}
	id, _ := created["id"].(string)
	if id == "" || response.Header.Get("Location") != "/v1/notes/"+id {
		t.Fatalf("created note or location = %#v, %q", created, response.Header.Get("Location"))
	}

	response, fetched := request(t, server.Client(), http.MethodGet, server.URL+"/v1/notes/"+id, "")
	response.Body.Close()
	if response.StatusCode != http.StatusOK || fetched["title"] != "Quarterly close" {
		t.Fatalf("get = %d %#v", response.StatusCode, fetched)
	}

	response, updated := request(t, server.Client(), http.MethodPut, server.URL+"/v1/notes/"+id, "{\"title\":\"Close reviewed\",\"body\":\"Approved\"}")
	response.Body.Close()
	if response.StatusCode != http.StatusOK || updated["title"] != "Close reviewed" {
		t.Fatalf("update = %d %#v", response.StatusCode, updated)
	}

	response, listed := request(t, server.Client(), http.MethodGet, server.URL+"/v1/notes", "")
	response.Body.Close()
	if response.StatusCode != http.StatusOK || listed["notes"] == nil {
		t.Fatalf("list = %d %#v", response.StatusCode, listed)
	}

	response, _ = request(t, server.Client(), http.MethodDelete, server.URL+"/v1/notes/"+id, "")
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d", response.StatusCode)
	}
	response, missing := request(t, server.Client(), http.MethodGet, server.URL+"/v1/notes/"+id, "")
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound || missing["error"] == nil {
		t.Fatalf("missing = %d %#v", response.StatusCode, missing)
	}
}

func TestRequestValidationAndBodyLimit(t *testing.T) {
	server := testServer()
	defer server.Close()
	cases := []struct {
		name, body string
		want       int
	}{
		{name: "unknown field", body: "{\"title\":\"x\",\"body\":\"y\",\"admin\":true}", want: http.StatusBadRequest},
		{name: "trailing value", body: "{\"title\":\"x\",\"body\":\"y\"} {}", want: http.StatusBadRequest},
		{name: "missing title", body: "{\"title\":\"  \",\"body\":\"y\"}", want: http.StatusBadRequest},
		{name: "oversized", body: "{\"title\":\"x\",\"body\":\"" + strings.Repeat("a", maxRequestBody) + "\"}", want: http.StatusRequestEntityTooLarge},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			response, result := request(t, server.Client(), http.MethodPost, server.URL+"/v1/notes", tt.body)
			response.Body.Close()
			if response.StatusCode != tt.want || result["error"] == nil {
				t.Fatalf("response = %d %#v", response.StatusCode, result)
			}
		})
	}
}

func TestConcurrentCreatesUseUniqueIDs(t *testing.T) {
	server := testServer()
	defer server.Close()
	const count = 24
	type createResult struct {
		status int
		id     string
		err    error
	}
	results := make(chan createResult, count)
	var group sync.WaitGroup
	for index := 0; index < count; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			body := strings.NewReader(fmt.Sprintf("{\"title\":\"Note %d\",\"body\":\"body\"}", index))
			response, err := server.Client().Post(server.URL+"/v1/notes", "application/json", body)
			if err != nil {
				results <- createResult{err: err}
				return
			}
			defer response.Body.Close()
			var result map[string]any
			if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
				results <- createResult{err: err}
				return
			}
			id, _ := result["id"].(string)
			results <- createResult{status: response.StatusCode, id: id}
		}(index)
	}
	group.Wait()
	close(results)
	seen := make(map[string]bool)
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.status != http.StatusCreated {
			t.Fatalf("create status = %d", result.status)
		}
		if result.id == "" || seen[result.id] {
			t.Fatalf("duplicate or empty ID %q", result.id)
		}
		seen[result.id] = true
	}
	if len(seen) != count {
		t.Fatalf("created %d notes, want %d", len(seen), count)
	}
}
