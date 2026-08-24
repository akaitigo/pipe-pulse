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
	if got.Source != "fixture" || got.RunURLOrigin != "https://github.com" || got.Overall.TotalRuns != 1 || got.Overall.ScoreBreakdown.EligibleRuns != 1 || len(got.Repositories) != 1 || got.Repositories[0].Runs[0].Status != "success" || got.Repositories[0].Runs[0].Conclusion != got.Repositories[0].Runs[0].Status {
		t.Fatalf("dashboard = %#v", got)
	}
	if got.Collection.ConfiguredRepositories != 1 || got.Collection.CompleteRepositories != 1 || got.Collection.PartialRepositories != 0 || got.Collection.FailedRepositories != 0 || got.Collection.MaxRunsPerRepository != 300 {
		t.Fatalf("collection = %#v", got.Collection)
	}
	if !got.Collection.ObservationFrom.Equal(got.Collection.ObservationTo.Add(-domain.ObservationPeriod)) || !got.Collection.StartedAt.Equal(got.Collection.ObservationTo) || !got.Collection.CompletedAt.Equal(got.GeneratedAt) || !got.Collection.CacheExpiresAt.Equal(got.Collection.CompletedAt.Add(time.Minute)) {
		t.Fatalf("collection times = %#v", got.Collection)
	}
	if len(got.RepositoryCollection) != 1 || got.RepositoryCollection[0].Status != dashboard.CollectionStatusComplete || got.RepositoryCollection[0].ListedRuns != 1 || got.RepositoryCollection[0].EligibleRuns != 1 || got.RepositoryCollection[0].LatestCompletedAt == nil || got.RepositoryCollection[0].Warning != nil {
		t.Fatalf("repository collection = %#v", got.RepositoryCollection)
	}
	if got.Repositories[0].MTTRSeconds != nil || got.Repositories[0].LatestEligibleConclusion == nil || *got.Repositories[0].LatestEligibleConclusion != domain.ConclusionSuccess || got.Repositories[0].LatestCompletedAt == nil || got.Repositories[0].OpenFailureEpisodes != 0 || got.Repositories[0].ScoreBreakdown.EligibleRuns != 1 || got.Repositories == nil || got.RepositoryCollection == nil || got.Warnings == nil || len(got.Warnings) != 0 {
		t.Fatalf("nullable/array contract = MTTR:%v repository_collection:%#v warnings:%#v", got.Repositories[0].MTTRSeconds, got.RepositoryCollection, got.Warnings)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw response: %v", err)
	}
	for _, key := range []string{"collection", "repository_collection", "repositories", "warnings"} {
		if _, exists := raw[key]; !exists {
			t.Errorf("dashboard JSON missing %q", key)
		}
	}
	if !strings.Contains(response.Body.String(), `"warning":null`) || !strings.Contains(response.Body.String(), `"repository_collection":[`) {
		t.Fatalf("JSON null/array shape = %s", response.Body.String())
	}
}

func TestDashboardRunEvidenceJSONUsesStringIDsAndNullTimestamps(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := singleRunCollector{run: domain.WorkflowRun{
		Repository:   "owner/repo",
		RunID:        9007199254740993,
		Attempt:      1,
		WorkflowID:   9007199254740995,
		WorkflowName: "CI",
		HeadSHA:      "abcdef123456",
		HeadBranch:   "main",
		Event:        "push",
		Status:       domain.StatusCompleted,
		Conclusion:   domain.ConclusionFailure,
		URL:          "https://evil.example/owner/repo/actions/runs/9007199254740993",
	}}
	service := dashboard.NewService(collector, []string{"owner/repo"}, "fixture", "https://github.com", func() time.Time { return now })
	response := httptest.NewRecorder()
	NewHandler(service, nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var raw struct {
		Repositories []struct {
			LatestCompletedAt json.RawMessage              `json:"latest_completed_at"`
			Runs              []map[string]json.RawMessage `json:"runs"`
		} `json:"repositories"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw response: %v", err)
	}
	if len(raw.Repositories) != 1 || len(raw.Repositories[0].Runs) != 1 {
		t.Fatalf("raw repositories = %#v", raw.Repositories)
	}
	run := raw.Repositories[0].Runs[0]
	if string(run["run_id"]) != `"9007199254740993"` || string(run["workflow_id"]) != `"9007199254740995"` {
		t.Fatalf("ID JSON = run:%s workflow:%s", run["run_id"], run["workflow_id"])
	}
	for _, field := range []string{"created_at", "started_at", "completed_at"} {
		if string(run[field]) != "null" {
			t.Errorf("%s = %s, want null", field, run[field])
		}
	}
	if string(raw.Repositories[0].LatestCompletedAt) != "null" || string(run["status"]) != string(run["conclusion"]) || string(run["url"]) != `""` {
		t.Fatalf("nullable/alias/safe URL JSON = latest:%s status:%s conclusion:%s url:%s", raw.Repositories[0].LatestCompletedAt, run["status"], run["conclusion"], run["url"])
	}
}

func TestDashboardEmptyCollectionsEncodeAsArrays(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	service := dashboard.NewService(singleRunCollector{}, nil, "fixture", "https://github.com", func() time.Time { return now })
	handler := NewHandler(service, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var payload struct {
		Repositories         []json.RawMessage `json:"repositories"`
		RepositoryCollection []json.RawMessage `json:"repository_collection"`
		Warnings             []string          `json:"warnings"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Repositories == nil || payload.RepositoryCollection == nil || payload.Warnings == nil {
		t.Fatalf("nil JSON arrays in %s", response.Body.String())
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
		HeadSHA:      "abcdef123456",
		HeadBranch:   "main",
		Event:        "push",
		Status:       domain.StatusCompleted,
		Conclusion:   domain.ConclusionSuccess,
		CreatedAt:    now.Add(-2 * time.Minute),
		StartedAt:    now.Add(-time.Minute),
		CompletedAt:  now,
		URL:          "",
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

func (collector singleRunCollector) ListWorkflowRuns(ctx context.Context, _ string, _ domain.ObservationWindow) (domain.CollectionResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.CollectionResult{Runs: []domain.WorkflowRun{}}, err
	}
	return domain.CollectionResult{Runs: []domain.WorkflowRun{collector.run}, ListedRuns: 1}, nil
}

func (collector singleRunCollector) MaxRunsPerRepository() int { return 300 }

func TestJSONDoesNotEscapeOrdinaryURLsUnexpectedly(t *testing.T) {
	t.Parallel()
	response := httptest.NewRecorder()
	writeJSON(response, http.StatusOK, map[string]string{"url": "https://example.test/?a=1&b=2"})
	if !strings.Contains(response.Body.String(), `\u0026`) {
		t.Fatal("encoding/json default escaping changed unexpectedly")
	}
}
