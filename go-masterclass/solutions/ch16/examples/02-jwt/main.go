package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	key := []byte("local-demo-key-with-at-least-32-bytes")
	claims := jwt.RegisteredClaims{Issuer: "auth-demo", Subject: "user-42", Audience: []string{"notes-api"}, ExpiresAt: jwt.NewNumericDate(time.Unix(2_000_000_000, 0))}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	encoded, err := token.SignedString(key)
	if err != nil {
		panic(err)
	}
	parsed, err := jwt.ParseWithClaims(encoded, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return key, nil
	}, jwt.WithIssuer("auth-demo"), jwt.WithAudience("notes-api"), jwt.WithExpirationRequired())
	if err != nil {
		panic(err)
	}
	fmt.Printf("valid=%t subject=%s\n", parsed.Valid, parsed.Claims.(*jwt.RegisteredClaims).Subject)
}
