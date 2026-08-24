// Package httpapi exposes the read-only Pipe Pulse HTTP API.
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/akaitigo/pipe-pulse/internal/dashboard"
	"github.com/akaitigo/pipe-pulse/internal/domain"
)

var (
	errEmptyDashboardQuery   = errors.New("クエリを空にできません")
	errInvalidDashboardQuery = errors.New("クエリの形式が正しくありません")
	errUnknownDashboardQuery = errors.New("指定できるクエリは window_days のみです")
	errDuplicateWindowDays   = errors.New("window_days は1つだけ指定してください")
	errEmptyWindowDays       = errors.New("window_days を空にできません")
	errNonIntegerWindowDays  = errors.New("window_days は整数で指定してください")
	errUnsupportedWindowDays = errors.New("window_days は 7、30、90 のいずれかを指定してください")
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
		days, err := observationWindowDays(request.URL)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		snapshot, err := service.SnapshotForDays(request.Context(), days)
		if err != nil {
			// The parser and service deliberately enforce the same allowlist. Keep
			// this fallback fixed rather than reflecting unexpected values.
			writeJSON(response, http.StatusBadRequest, errorResponse{Error: errUnsupportedWindowDays.Error()})
			return
		}
		writeJSON(response, http.StatusOK, snapshot)
	})
	mux.HandleFunc("/api/v1/dashboard", methodNotAllowed)
	mux.Handle("/", ui)
	return securityHeaders(mux)
}

type errorResponse struct {
	Error string `json:"error"`
}

func observationWindowDays(requestURL *url.URL) (int, error) {
	if requestURL.RawQuery == "" {
		if requestURL.ForceQuery {
			return 0, errEmptyDashboardQuery
		}
		return domain.DefaultObservationWindowDays, nil
	}
	for _, part := range strings.Split(requestURL.RawQuery, "&") {
		if part == "" {
			return 0, errInvalidDashboardQuery
		}
	}
	values, err := url.ParseQuery(requestURL.RawQuery)
	if err != nil {
		return 0, errInvalidDashboardQuery
	}
	for key := range values {
		if key != "window_days" {
			return 0, errUnknownDashboardQuery
		}
	}
	selected, exists := values["window_days"]
	if !exists {
		return 0, errUnknownDashboardQuery
	}
	if len(selected) != 1 {
		return 0, errDuplicateWindowDays
	}
	if selected[0] == "" {
		return 0, errEmptyWindowDays
	}
	days, err := strconv.Atoi(selected[0])
	if err != nil {
		return 0, errNonIntegerWindowDays
	}
	if strconv.Itoa(days) != selected[0] {
		return 0, errUnsupportedWindowDays
	}
	if !domain.SupportedObservationWindowDays(days) {
		return 0, errUnsupportedWindowDays
	}
	return days, nil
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
