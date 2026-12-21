package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	text := "café"
	fmt.Println("bytes:", len(text), "runes:", utf8.RuneCountInString(text))
	for offset, character := range text {
		fmt.Printf("byte %d: %q\n", offset, character)
	}
	fmt.Println("first byte:", text[0])
}
