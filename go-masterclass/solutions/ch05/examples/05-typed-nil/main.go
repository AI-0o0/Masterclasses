package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	var readerPointer *strings.Reader
	var reader io.Reader = readerPointer
	fmt.Println("pointer is nil:", readerPointer == nil)
	fmt.Println("interface is nil:", reader == nil)

	var missing io.Reader
	fmt.Println("empty interface is nil:", missing == nil)
}
