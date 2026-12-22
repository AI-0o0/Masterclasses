package httpapi

import (
	"encoding/json"
	"net/http"
)

type Version struct {
	Version   string
	Commit    string
	BuildDate string
}

func New(version Version) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"version": version.Version, "commit": version.Commit, "build_date": version.BuildDate})
	})
	return mux
}
