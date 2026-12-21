package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fail("expected a mode and one value")
	}
	result, err := Convert(os.Args[1], os.Args[2])
	if err != nil {
		fail(err.Error())
	}
	fmt.Println(result)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "error:", message)
	fmt.Fprintln(os.Stderr, "usage: unitconv (c-to-f|km-to-m) VALUE")
	os.Exit(2)
}
