// Package httpapi exposes the read-only Pipe Pulse HTTP API.
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/akaitigo/pipe-pulse/internal/dashboard"
)

// NewHandler mounts API routes ahead of the UI fallback handler.
func NewHandler(service *dashboard.Service, ui http.Handler) http.Handler {
	if ui == nil {
		ui = http.NotFoundHandler()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, struct {
			Status string `json:"status"`
		}{Status: "ok"})
	})
	mux.HandleFunc("/healthz", methodNotAllowed)
	mux.HandleFunc("GET /api/v1/dashboard", func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Cache-Control", "no-store")
		writeJSON(response, http.StatusOK, service.Snapshot(request.Context()))
	})
	mux.HandleFunc("/api/v1/dashboard", methodNotAllowed)
	mux.Handle("/", ui)
	return securityHeaders(mux)
}

func methodNotAllowed(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Allow", http.MethodGet)
	http.Error(response, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(response, request)
	})
}
