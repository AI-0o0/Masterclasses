package auth

import (
	"errors"
	"sync"
	"testing"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	service, err := NewService([]byte("unit-test-signing-key-at-least-32-bytes-long"))
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestRegistrationLoginAndRefreshRotation(t *testing.T) {
	service := newTestService(t)
	user, err := service.Register(" Person@Example.com ", "long-enough-demo-password")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "person@example.com" || user.Role != RoleCustomer {
		t.Fatalf("unexpected user: %+v", user)
	}
	pair, err := service.Login(user.Email, "long-enough-demo-password")
	if err != nil {
		t.Fatal(err)
	}
	principal, err := service.Authenticate(pair.AccessToken)
	if err != nil || principal.UserID != user.ID {
		t.Fatalf("authenticate: principal=%+v err=%v", principal, err)
	}
	rotated, err := service.Refresh(pair.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.RefreshToken == pair.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	if _, err := service.Refresh(pair.RefreshToken); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("replay error = %v", err)
	}
	if _, err := service.Refresh(rotated.RefreshToken); err != nil {
		t.Fatalf("new token rejected: %v", err)
	}
}

func TestSafeCredentialFailures(t *testing.T) {
	service := newTestService(t)
	if _, err := service.Register("person@example.com", "long-enough-demo-password"); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ email, password string }{{"person@example.com", "wrong-password-value"}, {"missing@example.com", "wrong-password-value"}} {
		if _, err := service.Login(input.email, input.password); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("login error = %v", err)
		}
	}
	if _, err := service.Register("person@example.com", "long-enough-demo-password"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate error = %v", err)
	}
}

func TestRefreshIsSingleUseUnderConcurrency(t *testing.T) {
	service := newTestService(t)
	if _, err := service.Register("person@example.com", "long-enough-demo-password"); err != nil {
		t.Fatal(err)
	}
	pair, err := service.Login("person@example.com", "long-enough-demo-password")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := service.Refresh(pair.RefreshToken); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("successful refreshes=%d, want one", successes)
	}
}
