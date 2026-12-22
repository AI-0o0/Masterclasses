package main

import (
	"bytes"
	"fmt"
	"sync"
)

var buffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func main() {
	buffer := buffers.Get().(*bytes.Buffer)
	buffer.Reset()
	_, _ = buffer.WriteString("settlement ready")
	fmt.Printf("message=%s\n", buffer.String())
	buffer.Reset()
	buffers.Put(buffer)
}
