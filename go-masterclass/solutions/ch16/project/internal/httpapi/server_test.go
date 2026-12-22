package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/masterclass/auth-service/internal/auth"
)

func setup(t *testing.T) (*auth.Service, *Server, auth.TokenPair) {
	t.Helper()
	service, err := auth.NewService([]byte("http-test-signing-key-at-least-32-bytes-long"))
	if err != nil {
		t.Fatal(err)
	}
	server := New(service)
	if _, err := service.Register("person@example.com", "long-enough-demo-password"); err != nil {
		t.Fatal(err)
	}
	pair, err := service.Login("person@example.com", "long-enough-demo-password")
	if err != nil {
		t.Fatal(err)
	}
	return service, server, pair
}

func TestLoginMeAndRoleDenial(t *testing.T) {
	_, server, pair := setup(t)
	request := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	request.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "customer") {
		t.Fatalf("me response=%d %s", response.Code, response.Body.String())
	}
	request = httptest.NewRequest(http.MethodGet, "/v1/audit", nil)
	request.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("audit status=%d", response.Code)
	}
}

func TestStrictBodiesAndGenericLoginFailure(t *testing.T) {
	_, server, _ := setup(t)
	bodies := []string{
		"{\"email\":\"person@example.com\",\"password\":\"long-enough-demo-password\",\"extra\":true}",
		"{\"email\":\"person@example.com\",\"password\":\"long-enough-demo-password\"} {}",
	}
	for _, body := range bodies {
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(body))
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("strict decode status=%d body=%s", response.Code, body)
		}
	}
	oversized := "{\"email\":\"person@example.com\",\"password\":\"" + strings.Repeat("x", 5000) + "\"}"
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(oversized))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized status=%d", response.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/auth/login", bytes.NewBufferString("{\"email\":\"missing@example.com\",\"password\":\"long-enough-demo-password\"}"))
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || response.Body.String() != "invalid credentials\n" {
		t.Fatalf("login failure=%d %q", response.Code, response.Body.String())
	}
}

func TestRefreshHandler(t *testing.T) {
	_, server, pair := setup(t)
	body := "{\"refresh_token\":\"" + pair.RefreshToken + "\"}"
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/refresh", strings.NewReader(body))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("refresh=%d %s", response.Code, response.Body.String())
	}
	var rotated auth.TokenPair
	if err := json.Unmarshal(response.Body.Bytes(), &rotated); err != nil {
		t.Fatal(err)
	}
	if rotated.RefreshToken == pair.RefreshToken {
		t.Fatal("refresh token did not rotate")
	}
}
