package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/masterclass/observable-notes/internal/notes"
	"example.com/masterclass/observable-notes/internal/observability"
)

type fakeRepository struct {
	next   int64
	values map[int64]notes.Note
}

func newFake() *fakeRepository { return &fakeRepository{values: make(map[int64]notes.Note)} }

func testHandler(repository notes.Repository, readiness func(context.Context) error) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(repository, readiness, observability.New(logger, nil))
}
func (repository *fakeRepository) Create(_ context.Context, title, body string) (notes.Note, error) {
	repository.next++
	now := time.Now().UTC()
	value := notes.Note{ID: repository.next, Title: title, Body: body, CreatedAt: now, UpdatedAt: now}
	repository.values[value.ID] = value
	return value, nil
}
func (repository *fakeRepository) Get(_ context.Context, id int64) (notes.Note, error) {
	value, ok := repository.values[id]
	if !ok {
		return notes.Note{}, notes.ErrNotFound
	}
	return value, nil
}
func (repository *fakeRepository) List(_ context.Context, limit, offset int) ([]notes.Note, error) {
	if limit < 1 || offset < 0 {
		return nil, errors.New("invalid page")
	}
	result := make([]notes.Note, 0, len(repository.values))
	for _, value := range repository.values {
		result = append(result, value)
	}
	return result, nil
}
func (repository *fakeRepository) Update(_ context.Context, id int64, title, body string) (notes.Note, error) {
	value, ok := repository.values[id]
	if !ok {
		return notes.Note{}, notes.ErrNotFound
	}
	value.Title, value.Body, value.UpdatedAt = title, body, time.Now().UTC()
	repository.values[id] = value
	return value, nil
}
func (repository *fakeRepository) Delete(_ context.Context, id int64) error {
	if _, ok := repository.values[id]; !ok {
		return notes.ErrNotFound
	}
	delete(repository.values, id)
	return nil
}

func TestCreateAndGet(t *testing.T) {
	server := httptest.NewServer(testHandler(newFake(), func(context.Context) error { return nil }))
	defer server.Close()
	response, err := server.Client().Post(server.URL+"/v1/notes", "application/json", strings.NewReader("{\"title\":\"Close\",\"body\":\"Review\"}"))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", response.StatusCode)
	}
	var result map[string]any
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	id := int64(result["id"].(float64))
	fetched, err := server.Client().Get(server.URL + "/v1/notes/" + strconv.FormatInt(id, 10))
	if err != nil {
		t.Fatal(err)
	}
	defer fetched.Body.Close()
	if fetched.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d", fetched.StatusCode)
	}
}

func TestInvalidRequestAndMissingNote(t *testing.T) {
	server := httptest.NewServer(testHandler(newFake(), func(context.Context) error { return nil }))
	defer server.Close()
	response, err := server.Client().Post(server.URL+"/v1/notes", "application/json", strings.NewReader("{\"title\":\"\",\"body\":\"x\"}"))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid status = %d", response.StatusCode)
	}
	response, err = server.Client().Get(server.URL + "/v1/notes/99")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing status = %d", response.StatusCode)
	}
}

func TestHealthAndReadinessAreSeparate(t *testing.T) {
	server := httptest.NewServer(testHandler(newFake(), func(context.Context) error { return errors.New("database offline") }))
	defer server.Close()
	health, err := server.Client().Get(server.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	health.Body.Close()
	if health.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", health.StatusCode)
	}
	ready, err := server.Client().Get(server.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	ready.Body.Close()
	if ready.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("ready status = %d", ready.StatusCode)
	}
}

func TestReadySucceedsWhenDependencyIsAvailable(t *testing.T) {
	server := httptest.NewServer(testHandler(newFake(), func(context.Context) error { return nil }))
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("ready status = %d", response.StatusCode)
	}
}
