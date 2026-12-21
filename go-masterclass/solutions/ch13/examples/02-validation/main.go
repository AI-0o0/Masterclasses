package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type createNoteRequest struct {
	Title string
	Body  string
}

func decodeCreateNote(w http.ResponseWriter, r *http.Request) (createNoteRequest, int, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request createNoteRequest
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return createNoteRequest{}, http.StatusRequestEntityTooLarge, err
		}
		return createNoteRequest{}, http.StatusBadRequest, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return createNoteRequest{}, http.StatusBadRequest, errors.New("request must contain one JSON value")
	}
	request.Title = strings.TrimSpace(request.Title)
	if request.Title == "" {
		return createNoteRequest{}, http.StatusBadRequest, errors.New("title is required")
	}
	return request, http.StatusOK, nil
}

func main() {
	encoded, err := json.Marshal(createNoteRequest{Title: " Quarterly close ", Body: "close"})
	if err != nil {
		panic(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/notes", bytes.NewReader(encoded))
	decoded, _, err := decodeCreateNote(httptest.NewRecorder(), request)
	if err != nil {
		panic(err)
	}
	fmt.Println(decoded.Title)
}
