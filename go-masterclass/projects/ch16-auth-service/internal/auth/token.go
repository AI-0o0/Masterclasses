package auth

import "errors"

type Principal struct {
	UserID string
	Role   Role
}

func hashPassword(password string) (string, error) {
	return "", errors.New("TODO: encode a salted Argon2id record")
}

func verifyPassword(password, record string) bool { return false }
func issueAccessToken(secret []byte, user User) (string, error) {
	return "", errors.New("TODO: issue a short-lived JWT")
}
func verifyAccessToken(secret []byte, raw string) (Principal, error) {
	return Principal{}, ErrInvalidCredentials
}
