package cryptobox

import "testing"

func TestSealOpenAndAuthentication(t *testing.T) {
	box, err := New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := box.Seal([]byte("webhook-secret-value"))
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := box.Open(ciphertext)
	if err != nil || string(plaintext) != "webhook-secret-value" {
		t.Fatalf("plain=%q err=%v", plaintext, err)
	}
	ciphertext[len(ciphertext)-1] ^= 0xff
	if _, err := box.Open(ciphertext); err == nil {
		t.Fatal("tampering accepted")
	}
}
