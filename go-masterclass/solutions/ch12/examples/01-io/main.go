package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	input := strings.NewReader("ledger\nauth\n")
	limited := io.LimitReader(input, 1024)
	scanner := bufio.NewScanner(limited)
	for scanner.Scan() {
		fmt.Println("service:", scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("read error:", err)
	}
}
