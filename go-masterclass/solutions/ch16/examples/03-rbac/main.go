package main

import (
	"fmt"
	"net/http"
)

type Principal struct{ UserID, Role string }

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := r.Context().Value(principalKey{}).(Principal)
		if !ok || principal.Role != role {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type principalKey struct{}

func main() {
	protected := requireRole("auditor", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	fmt.Printf("audit_route_wrapped=%t\n", protected != nil)
}
