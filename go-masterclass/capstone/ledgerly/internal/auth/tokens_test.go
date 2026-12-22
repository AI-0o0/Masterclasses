package auth

import "testing"

func TestPasswordAndAccessToken(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("correct horse battery staple", hash) || VerifyPassword("wrong password value", hash) {
		t.Fatal("password verification failed")
	}
	manager, err := NewManager([]byte("test-signing-key-that-is-long-enough-for-hmac"))
	if err != nil {
		t.Fatal(err)
	}
	principal := Principal{UserID: "user-1", OrganizationID: "org-1", Role: RoleOperator}
	token, _, err := manager.Issue(principal)
	if err != nil {
		t.Fatal(err)
	}
	got, err := manager.Verify(token)
	if err != nil || got != principal {
		t.Fatalf("principal=%+v err=%v", got, err)
	}
	if _, err := manager.Verify(token + "x"); err == nil {
		t.Fatal("tampered token accepted")
	}
}
