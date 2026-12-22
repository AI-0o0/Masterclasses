package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthVersion(t *testing.T) {
	h := New(Version{"1.0.0", "abc", "today"})
	for _, tc := range []struct{ path, want string }{{"/health", "ok"}, {"/version", "1.0.0"}} {
		r := httptest.NewRequest("GET", tc.path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatalf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
