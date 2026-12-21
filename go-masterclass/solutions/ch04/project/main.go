package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"example.com/go-masterclass/ch04-inventory/inventory"
)

func run(input io.Reader, output, errorOutput io.Writer) error {
	var catalog inventory.Catalog
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 1024), 64*1024)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "quit" {
			if _, err := fmt.Fprintln(output, "bye"); err != nil {
				return err
			}
			return nil
		}
		if err := command(&catalog, fields, output); err != nil {
			if _, writeErr := fmt.Fprintln(errorOutput, "error:", err); writeErr != nil {
				return writeErr
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read commands: %w", err)
	}
	return nil
}
func command(catalog *inventory.Catalog, fields []string, output io.Writer) error {
	switch fields[0] {
	case "add":
		if len(fields) != 5 {
			return fmt.Errorf("usage: add SKU NAME UNIT_CENTS QUANTITY")
		}
		price, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid unit cents: %w", err)
		}
		qty, err := strconv.Atoi(fields[4])
		if err != nil {
			return fmt.Errorf("invalid quantity: %w", err)
		}
		item, err := inventory.NewItem(fields[1], fields[2], price, qty)
		if err != nil {
			return err
		}
		if err := catalog.Add(item); err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "added %s\n", fields[1])
		return err
	case "show":
		if len(fields) != 2 {
			return fmt.Errorf("usage: show SKU")
		}
		item, ok := catalog.Get(fields[1])
		if !ok {
			return fmt.Errorf("sku %q not found", fields[1])
		}
		_, err := fmt.Fprintf(output, "%s %s unit=%d cents stock=%d\n", item.SKU, item.Name, item.UnitCents, item.Quantity)
		return err
	case "adjust":
		if len(fields) != 3 {
			return fmt.Errorf("usage: adjust SKU DELTA")
		}
		delta, err := strconv.Atoi(fields[2])
		if err != nil {
			return fmt.Errorf("invalid delta: %w", err)
		}
		item, err := catalog.Adjust(fields[1], delta)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "stock %s=%d\n", item.SKU, item.Quantity)
		return err
	case "list":
		if len(fields) != 1 {
			return fmt.Errorf("usage: list")
		}
		for _, item := range catalog.List() {
			if _, err := fmt.Fprintf(output, "%s %s unit=%d cents stock=%d\n", item.SKU, item.Name, item.UnitCents, item.Quantity); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", fields[0])
	}
}
func main() {
	if err := run(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
