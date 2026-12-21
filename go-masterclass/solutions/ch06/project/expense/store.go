package expense

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

var csvHeader = []string{"category", "amount_cents", "description"}

func Load(path string) ([]Expense, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open expense file %q: %w", path, err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read expense header: %w", err)
	}
	if len(header) != len(csvHeader) {
		return nil, fmt.Errorf("invalid expense header: expected 3 columns")
	}
	for i := range csvHeader {
		if header[i] != csvHeader[i] {
			return nil, fmt.Errorf("invalid expense header: column %d must be %q", i+1, csvHeader[i])
		}
	}
	var items []Expense
	recordNumber := 1
	for {
		record, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		recordNumber++
		if readErr != nil {
			return nil, fmt.Errorf("read expense record %d: %w", recordNumber, readErr)
		}
		if len(record) != 3 {
			return nil, fmt.Errorf("expense record %d: expected 3 columns", recordNumber)
		}
		cents, parseErr := strconv.ParseInt(record[1], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("expense record %d amount: %w", recordNumber, parseErr)
		}
		item := Expense{Category: record[0], AmountCents: cents, Description: record[2]}
		if validateErr := item.Validate(); validateErr != nil {
			return nil, fmt.Errorf("expense record %d: %w", recordNumber, validateErr)
		}
		items = append(items, item)
	}
	return items, nil
}
func Save(path string, items []Expense) error {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(csvHeader); err != nil {
		return fmt.Errorf("write expense header: %w", err)
	}
	for i, item := range items {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("expense %d: %w", i+1, err)
		}
		record := []string{item.Category, strconv.FormatInt(item.AmountCents, 10), item.Description}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write expense %d: %w", i+1, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("encode expenses: %w", err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
		return fmt.Errorf("save expense file %q: %w", path, err)
	}
	return nil
}
