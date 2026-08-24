package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/dashboard"
	"github.com/akaitigo/pipe-pulse/internal/domain"
)

func TestHealthz(t *testing.T) {
	t.Parallel()
	handler := testHandler()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("response = %d %q", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := response.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
}

func TestDashboardContract(t *testing.T) {
	t.Parallel()
	handler := testHandler()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	var got dashboard.Snapshot
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Source != "fixture" || got.RunURLOrigin != "https://github.com" || got.Overall.TotalRuns != 1 || len(got.Repositories) != 1 || got.Repositories[0].Runs[0].Status != "success" {
		t.Fatalf("dashboard = %#v", got)
	}
	if got.Repositories[0].MTTRSeconds != nil || len(got.Warnings) != 0 {
		t.Fatalf("nullable/array contract = MTTR:%v warnings:%#v", got.Repositories[0].MTTRSeconds, got.Warnings)
	}
}

func TestMethodRestrictionAndUIFallback(t *testing.T) {
	t.Parallel()
	handler := testHandler()
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz status = %d, want 405", post.Code)
	}

	ui := httptest.NewRecorder()
	handler.ServeHTTP(ui, httptest.NewRequest(http.MethodGet, "/some-ui-route", nil))
	if ui.Code != http.StatusTeapot || ui.Body.String() != "ui fallback" {
		t.Fatalf("UI response = %d %q", ui.Code, ui.Body.String())
	}
}

func testHandler() http.Handler {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := singleRunCollector{run: domain.WorkflowRun{
		Repository:   "owner/repo",
		RunID:        1,
		Attempt:      1,
		WorkflowID:   1,
		WorkflowName: "CI",
		HeadSHA:      "abc",
		Status:       domain.StatusCompleted,
		Conclusion:   domain.ConclusionSuccess,
		CreatedAt:    now.Add(-2 * time.Minute),
		StartedAt:    now.Add(-time.Minute),
		CompletedAt:  now,
		URL:          "https://github.com/owner/repo/actions/runs/1",
	}}
	service := dashboard.NewService(collector, []string{"owner/repo"}, "fixture", "https://github.com", func() time.Time { return now })
	ui := http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusTeapot)
		_, _ = response.Write([]byte("ui fallback"))
	})
	return NewHandler(service, ui)
}

type singleRunCollector struct {
	run domain.WorkflowRun
}

func (collector singleRunCollector) ListWorkflowRuns(ctx context.Context, _ string) ([]domain.WorkflowRun, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []domain.WorkflowRun{collector.run}, nil
}

func TestJSONDoesNotEscapeOrdinaryURLsUnexpectedly(t *testing.T) {
	t.Parallel()
	response := httptest.NewRecorder()
	writeJSON(response, http.StatusOK, map[string]string{"url": "https://example.test/?a=1&b=2"})
	if !strings.Contains(response.Body.String(), `\u0026`) {
		t.Fatal("encoding/json default escaping changed unexpectedly")
	}
}
