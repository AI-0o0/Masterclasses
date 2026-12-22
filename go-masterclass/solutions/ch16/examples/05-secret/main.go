package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	key := strings.TrimSpace(os.Getenv("AUTH_SIGNING_KEY"))
	if len(key) < 32 {
		fmt.Println("startup rejected: signing key must contain at least 32 bytes")
		return
	}
	fmt.Printf("signing_key_configured=true length=%d\n", len(key))
}
