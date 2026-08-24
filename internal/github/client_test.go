package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientFollowsNextLinkAndSendsRequiredHeaders(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.URL.Path != "/repos/octo/demo/actions/runs" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := request.Header.Get("Accept"); got != acceptHeader {
			t.Errorf("Accept = %q", got)
		}
		if got := request.Header.Get("X-GitHub-Api-Version"); got != DefaultAPIVersion {
			t.Errorf("X-GitHub-Api-Version = %q", got)
		}
		if got := request.Header.Get("User-Agent"); got != userAgent {
			t.Errorf("User-Agent = %q", got)
		}

		marker := request.URL.Query().Get("cursor")
		if marker == "" {
			if request.URL.Query().Get("status") != "completed" || request.URL.Query().Get("per_page") != "100" || request.URL.Query().Get("created") != ">=2026-05-26T10:00:00Z" {
				t.Errorf("initial query = %q", request.URL.RawQuery)
			}
			response.Header().Set("Link", `</repos/octo/demo/actions/runs?cursor=opaque>; rel="next", </last>; rel="last"`)
			writeWorkflowPage(t, response, workflowPayload(2, 1, "failure"))
			return
		}
		if marker != "opaque" {
			t.Errorf("cursor = %q, want exact Link cursor", marker)
		}
		writeWorkflowPage(t, response, workflowPayload(1, 1, "success"))
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, WebURL: "https://github.com", Token: "test-token", HTTPClient: server.Client(), MaxRuns: 150})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	if len(runs) != 2 || runs[0].RunID != 2 || runs[1].RunID != 1 {
		t.Fatalf("runs = %#v", runs)
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("request count = %d, want 2", got)
	}
}

func TestClientFetchesPriorSuccessfulRunAttemptsSerially(t *testing.T) {
	t.Parallel()
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		paths = append(paths, request.URL.Path)
		switch request.URL.Path {
		case "/repos/octo/demo/actions/runs":
			payload := workflowPayload(99, 2, "success")
			payload["created_at"] = "2026-08-24T08:00:00Z"
			writeWorkflowPage(t, response, payload)
		case "/repos/octo/demo/actions/runs/99/attempts/2":
			_ = json.NewEncoder(response).Encode(workflowPayload(99, 2, "success"))
		case "/repos/octo/demo/actions/runs/99/attempts/1":
			_ = json.NewEncoder(response).Encode(workflowPayload(99, 1, "failure"))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, WebURL: "https://github.com", Token: "token", HTTPClient: server.Client(), MaxRuns: 10, MaxAttemptRequests: 5})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	if len(runs) != 2 {
		t.Fatalf("len(runs) = %d, want 2", len(runs))
	}
	if runs[0].Attempt != 1 || runs[0].Conclusion != "failure" || runs[1].Attempt != 2 || runs[1].Conclusion != "success" {
		t.Fatalf("attempts = %#v", runs)
	}
	if runs[1].QueueSeconds() != 10 {
		t.Fatalf("latest QueueSeconds = %d, want attempt-specific 10", runs[1].QueueSeconds())
	}
	if !strings.HasSuffix(runs[0].URL, "/attempts/1") || !strings.HasSuffix(runs[1].URL, "/attempts/2") {
		t.Fatalf("attempt URLs = %q / %q", runs[0].URL, runs[1].URL)
	}
	wantPaths := []string{"/repos/octo/demo/actions/runs", "/repos/octo/demo/actions/runs/99/attempts/2", "/repos/octo/demo/actions/runs/99/attempts/1"}
	if fmt.Sprint(paths) != fmt.Sprint(wantPaths) {
		t.Fatalf("request paths = %v, want %v", paths, wantPaths)
	}
}

func TestClientFetchesPriorAttemptsWhenLatestAttemptFailed(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/repos/octo/demo/actions/runs":
			writeWorkflowPage(t, response, workflowPayload(99, 3, "failure"))
		case "/repos/octo/demo/actions/runs/99/attempts/3":
			_ = json.NewEncoder(response).Encode(workflowPayload(99, 3, "failure"))
		case "/repos/octo/demo/actions/runs/99/attempts/1":
			_ = json.NewEncoder(response).Encode(workflowPayload(99, 1, "failure"))
		case "/repos/octo/demo/actions/runs/99/attempts/2":
			_ = json.NewEncoder(response).Encode(workflowPayload(99, 2, "success"))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxAttemptRequests: 5})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	if len(runs) != 3 || runs[0].Conclusion != "failure" || runs[1].Conclusion != "success" || runs[2].Conclusion != "failure" {
		t.Fatalf("attempts = %#v", runs)
	}
}

func TestClientPrioritizesLatestAttemptWithinRequestBudget(t *testing.T) {
	t.Parallel()
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		paths = append(paths, request.URL.Path)
		switch request.URL.Path {
		case "/repos/octo/demo/actions/runs":
			payload := workflowPayload(77, 3, "success")
			payload["created_at"] = "2026-08-24T01:00:00Z"
			writeWorkflowPage(t, response, payload)
		case "/repos/octo/demo/actions/runs/77/attempts/3":
			_ = json.NewEncoder(response).Encode(workflowPayload(77, 3, "success"))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxAttemptRequests: 1})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "omitted 0 latest rerun attempts and 2 prior attempts") {
		t.Fatalf("ListWorkflowRuns() error = %v, want explicit omitted-attempt warning", err)
	}
	if len(runs) != 1 || runs[0].Attempt != 3 || runs[0].QueueSeconds() != 10 {
		t.Fatalf("runs = %#v", runs)
	}
	wantPaths := []string{"/repos/octo/demo/actions/runs", "/repos/octo/demo/actions/runs/77/attempts/3"}
	if fmt.Sprint(paths) != fmt.Sprint(wantPaths) {
		t.Fatalf("request paths = %v, want %v", paths, wantPaths)
	}
}

func TestClientReturnsOnlyAccuratePartialRunsWhenLatestAttemptBudgetIsExhausted(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/repos/octo/demo/actions/runs":
			writeWorkflowPage(t, response,
				workflowPayload(1, 2, "success"),
				workflowPayload(2, 2, "success"),
				workflowPayload(3, 1, "failure"),
			)
		case "/repos/octo/demo/actions/runs/1/attempts/2":
			_ = json.NewEncoder(response).Encode(workflowPayload(1, 2, "success"))
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxAttemptRequests: 1})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "omitted 1 latest rerun attempts and 1 prior attempts") {
		t.Fatalf("error = %v, want explicit attempt limit", err)
	}
	if len(runs) != 2 || runs[0].RunID != 1 || runs[0].Attempt != 2 || runs[1].RunID != 3 || runs[1].Attempt != 1 {
		t.Fatalf("partial runs = %#v, want fetched rerun 1 and ordinary run 3", runs)
	}
	for _, run := range runs {
		if run.RunID == 2 {
			t.Fatal("rerun with an unfetched latest attempt leaked into partial results")
		}
	}
}

func TestClientHonorsRunLimitWithoutFollowingLink(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		response.Header().Set("Link", `</should-not-be-requested>; rel="next"`)
		writeWorkflowPage(t, response,
			workflowPayload(1, 1, "success"),
			workflowPayload(2, 1, "failure"),
		)
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxRuns: 1})
	runs, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	if len(runs) != 1 || requests.Load() != 1 {
		t.Fatalf("len(runs) = %d, requests = %d; want 1/1", len(runs), requests.Load())
	}
}

func TestClientRejectsPaginationCycle(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		response.Header().Set("Link", "<"+request.URL.String()+">; rel=\"next\"")
		writeWorkflowPage(t, response)
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxPages: 5})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("error = %v, want cycle rejection", err)
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
}

func TestClientBoundsEndlesslyUniqueEmptyPages(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requestNumber := requests.Add(1)
		next := fmt.Sprintf("/repos/octo/demo/actions/runs?cursor=%d", requestNumber)
		response.Header().Set("Link", "<"+next+">; rel=\"next\"")
		writeWorkflowPage(t, response)
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client(), MaxPages: 3})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "exceeded 3 pages") {
		t.Fatalf("error = %v, want page-limit rejection", err)
	}
	if got := requests.Load(); got != 3 {
		t.Fatalf("requests = %d, want 3", got)
	}
}

func TestClientRefusesCrossOriginPagination(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Link", `<https://example.invalid/steal>; rel="next"`)
		writeWorkflowPage(t, response, workflowPayload(1, 1, "success"))
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, WebURL: "https://github.com", Token: "never-forward-me", HTTPClient: server.Client(), MaxRuns: 10})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "different origin") {
		t.Fatalf("error = %v, want cross-origin rejection", err)
	}
}

func TestClientRejectsCrossOriginRedirectBeforeForwardingAuthorization(t *testing.T) {
	t.Parallel()
	var targetRequests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		targetRequests.Add(1)
		t.Errorf("redirect target received Authorization %q", request.Header.Get("Authorization"))
		writeWorkflowPage(t, response)
	}))
	defer target.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		http.Redirect(response, request, target.URL+"/steal", http.StatusFound)
	}))
	defer origin.Close()

	client := mustClient(t, Options{BaseURL: origin.URL, WebURL: "https://github.com", Token: "never-forward-me", HTTPClient: origin.Client()})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), errCrossOriginRedirect.Error()) {
		t.Fatalf("error = %v, want redirect-origin rejection", err)
	}
	if got := targetRequests.Load(); got != 0 {
		t.Fatalf("redirect target requests = %d, want 0", got)
	}
}

func TestClientRetainsCallerRedirectPolicyForSameOrigin(t *testing.T) {
	t.Parallel()
	policyError := errors.New("caller stopped redirect")
	var policyCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/moved" {
			writeWorkflowPage(t, response)
			return
		}
		http.Redirect(response, request, "/moved", http.StatusFound)
	}))
	defer server.Close()
	httpClient := server.Client()
	httpClient.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		policyCalls.Add(1)
		return policyError
	}

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: httpClient})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), policyError.Error()) || policyCalls.Load() != 1 {
		t.Fatalf("error/calls = %v/%d", err, policyCalls.Load())
	}
}

func TestClientRedactsTokenFromAPIError(t *testing.T) {
	t.Parallel()
	const token = "github_pat_super-secret"
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusInternalServerError)
		_, _ = response.Write([]byte(`{"message":"accidentally echoed github_pat_super-secret"}`))
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, WebURL: "https://github.com", Token: token, HTTPClient: server.Client()})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil {
		t.Fatal("ListWorkflowRuns() error = nil")
	}
	if strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("unsafe error = %q", err)
	}
}

func TestClientRedactsTokenFromTransportError(t *testing.T) {
	t.Parallel()
	const token = "transport-secret"
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return nil, errors.New("transport saw " + request.Header.Get("Authorization"))
	})
	client := mustClient(t, Options{
		BaseURL:    "https://api.example.test",
		Token:      token,
		HTTPClient: &http.Client{Transport: transport},
	})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("unsafe error = %v", err)
	}
}

func TestClientReportsMalformedTimestamp(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		payload := workflowPayload(1, 1, "success")
		payload["created_at"] = "not-a-time"
		writeWorkflowPage(t, response, payload)
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, HTTPClient: server.Client()})
	_, err := client.ListWorkflowRuns(context.Background(), "octo/demo")
	if err == nil || !strings.Contains(err.Error(), "created_at") {
		t.Fatalf("error = %v, want created_at parse error", err)
	}
}

func TestClientValidatesInputs(t *testing.T) {
	t.Parallel()
	if _, err := NewClient(Options{BaseURL: "file:///tmp/github"}); err == nil {
		t.Fatal("NewClient() accepted a non-HTTP URL")
	}
	for _, version := range []string{"not-a-date", "2026-13-01", "2026-8-24"} {
		if _, err := NewClient(Options{BaseURL: "https://api.example.test", APIVersion: version}); err == nil {
			t.Errorf("NewClient() accepted API version %q", version)
		}
	}
	client := mustClient(t, Options{BaseURL: "https://api.example.test"})
	for _, repository := range []string{"", "owner", "owner/repo/extra", " owner/repo", "../repo"} {
		if _, err := client.ListWorkflowRuns(context.Background(), repository); err == nil {
			t.Errorf("ListWorkflowRuns(%q) error = nil", repository)
		}
	}
}

func TestClientDerivesAndValidatesRunURLOrigin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		options Options
		want    string
	}{
		{name: "public GitHub", options: Options{}, want: "https://github.com"},
		{name: "GitHub Enterprise inference", options: Options{BaseURL: "https://ghe.example/api/v3"}, want: "https://ghe.example"},
		{name: "explicit web origin", options: Options{BaseURL: "https://ghe.example/api/v3", WebURL: " https://code.example/ "}, want: "https://code.example"},
		{name: "default HTTPS port canonicalized", options: Options{BaseURL: "https://ghe.example:443/api/v3", WebURL: "https://CODE.example:443/"}, want: "https://code.example"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			client := mustClient(t, test.options)
			if got := client.RunURLOrigin(); got != test.want {
				t.Fatalf("RunURLOrigin() = %q, want %q", got, test.want)
			}
		})
	}

	for _, webURL := range []string{
		"http://code.example",
		"https://user@code.example",
		"https://code.example/path",
		"https://code.example?query=value",
		"https://code.example#fragment",
		"//code.example",
	} {
		if _, err := NewClient(Options{BaseURL: "https://ghe.example/api/v3", WebURL: webURL}); err == nil {
			t.Errorf("NewClient() accepted unsafe web URL %q", webURL)
		}
	}
}

func TestClientRejectsTokenOverNonLoopbackHTTP(t *testing.T) {
	t.Parallel()
	for _, apiURL := range []string{
		"http://example.test/api/v3",
		"http://api.github.com",
		"http://0.0.0.0:8080",
		"http://localhost.example:8080",
	} {
		if _, err := NewClient(Options{BaseURL: apiURL, Token: "secret"}); err == nil || !strings.Contains(err.Error(), "requires an HTTPS API URL") {
			t.Errorf("NewClient(%q) error = %v, want insecure-token rejection", apiURL, err)
		}
	}

	for _, apiURL := range []string{
		"http://localhost:8080",
		"http://127.0.0.1:8080",
		"http://127.0.0.2:8080",
		"http://[::1]:8080",
	} {
		if _, err := NewClient(Options{BaseURL: apiURL, Token: "test-only-secret"}); err == nil || !strings.Contains(err.Error(), "requires an explicit HTTPS web URL") {
			t.Errorf("NewClient(%q) without web URL error = %v, want explicit-web-origin rejection", apiURL, err)
		}

		client, err := NewClient(Options{BaseURL: apiURL, WebURL: "https://github.com", Token: "test-only-secret"})
		if err != nil {
			t.Errorf("NewClient(%q) error = %v", apiURL, err)
			continue
		}
		if got := client.RunURLOrigin(); got != "https://github.com" || !strings.HasPrefix(got, "https://") {
			t.Errorf("NewClient(%q) origin = %q, want explicit HTTPS origin", apiURL, got)
		}
	}
}

func TestClientSendsConfiguredAPIVersion(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if got := request.Header.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
			t.Errorf("X-GitHub-Api-Version = %q", got)
		}
		writeWorkflowPage(t, response)
	}))
	defer server.Close()

	client := mustClient(t, Options{BaseURL: server.URL, APIVersion: "2022-11-28", HTTPClient: server.Client()})
	if _, err := client.ListWorkflowRuns(context.Background(), "octo/demo"); err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
}

func TestNextURLRecognizesMultiValueRelation(t *testing.T) {
	t.Parallel()
	current := mustParseURL(t, "https://api.example.test/page/1")
	next, err := nextURL(current, []string{`<../page/2?x=a,b>; rel="prev next"`})
	if err != nil {
		t.Fatalf("nextURL() error = %v", err)
	}
	if next == nil || next.String() != "https://api.example.test/page/2?x=a,b" {
		t.Fatalf("nextURL() = %v", next)
	}
}

func mustClient(t *testing.T, options Options) *Client {
	t.Helper()
	if options.Now == nil {
		options.Now = func() time.Time {
			return time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
		}
	}
	client, err := NewClient(options)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	return client
}

func mustParseURL(t *testing.T, value string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(value)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	return parsed
}

func writeWorkflowPage(t *testing.T, response http.ResponseWriter, runs ...map[string]any) {
	t.Helper()
	response.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(response).Encode(map[string]any{"workflow_runs": runs}); err != nil {
		t.Errorf("encode response: %v", err)
	}
}

func workflowPayload(id int64, attempt int, conclusion string) map[string]any {
	return map[string]any{
		"id":             id,
		"name":           "CI",
		"status":         "completed",
		"conclusion":     conclusion,
		"run_attempt":    attempt,
		"workflow_id":    42,
		"head_sha":       "abc123",
		"head_branch":    "main",
		"event":          "push",
		"created_at":     "2026-08-24T09:00:00Z",
		"run_started_at": "2026-08-24T09:00:10Z",
		"updated_at":     "2026-08-24T09:03:10Z",
		"html_url":       fmt.Sprintf("https://github.com/octo/demo/actions/runs/%d", id),
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (function roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}
