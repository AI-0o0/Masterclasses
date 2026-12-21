package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Money struct {
	Currency string
	Minor    int64
}
type TransferRequest struct {
	Destination string
	AmountCents int64
}

func (money Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"currency": money.Currency, "minor": money.Minor})
}

func decodeRequest(input string) (TransferRequest, error) {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.DisallowUnknownFields()
	var request TransferRequest
	if err := decoder.Decode(&request); err != nil {
		return TransferRequest{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return TransferRequest{}, errors.New("multiple JSON values")
		}
		return TransferRequest{}, err
	}
	return request, nil
}

func main() {
	encoded, err := json.Marshal(Money{Currency: "USD", Minor: 1250})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(encoded))
	request, err := decodeRequest("{\"Destination\":\"acct-1\",\"AmountCents\":100}")
	if err != nil {
		panic(err)
	}
	fmt.Println("request accepted:", request.Destination, request.AmountCents)
}
