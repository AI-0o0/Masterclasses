package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	line := "  invoice-42, 1700  "
	fields := strings.Split(strings.TrimSpace(line), ",")
	id := strings.TrimSpace(fields[0])
	cents, err := strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 64)
	if err != nil {
		fmt.Println("invalid cents")
		return
	}
	var report strings.Builder
	fmt.Fprintf(&report, "%s: %d cents\n", strings.ToUpper(id), cents)
	fmt.Fprintf(&report, "display label: %q\n", id)
	fmt.Print(report.String())
}
