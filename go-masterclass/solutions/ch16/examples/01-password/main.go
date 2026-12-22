package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

func hashPassword(password string) string {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		panic(err)
	}
	derived := argon2.IDKey([]byte(password), salt, 1, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=2$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(derived))
}

func verifyPassword(password, salt string, expected []byte) bool {
	decoded, err := base64.RawStdEncoding.DecodeString(salt)
	if err != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), decoded, 1, 64*1024, 2, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func main() {
	encoded := hashPassword("correct horse battery staple")
	fmt.Printf("algorithm=argon2id stored_plaintext=false salt_unique=%t\n", encoded != hashPassword("correct horse battery staple"))
}
