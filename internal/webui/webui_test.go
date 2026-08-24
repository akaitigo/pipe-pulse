package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHandlerServesDashboardAndAssets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path         string
		contentType  string
		contains     string
		cacheControl string
	}{
		{path: "/", contentType: "text/html", contains: "Pipe Pulse", cacheControl: "no-store"},
		{path: "/index.html", contentType: "text/html", contains: "id=\"app\"", cacheControl: "no-store"},
		{path: "/assets/app.css", contentType: "text/css", contains: ":root", cacheControl: "public, max-age=0, must-revalidate"},
		{path: "/assets/app.js", contentType: "text/javascript", contains: "/api/v1/dashboard", cacheControl: "public, max-age=0, must-revalidate"},
	}

	handler := Handler()
	for _, test := range tests {
		test := test
		t.Run(test.path, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			result := response.Result()
			defer result.Body.Close()
			if result.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want %d", result.StatusCode, http.StatusOK)
			}
			if contentType := result.Header.Get("Content-Type"); !strings.Contains(contentType, test.contentType) {
				t.Errorf("Content-Type = %q, want it to contain %q", contentType, test.contentType)
			}
			body, err := io.ReadAll(result.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), test.contains) {
				t.Errorf("body does not contain %q", test.contains)
			}
			if result.Header.Get("Content-Security-Policy") == "" {
				t.Error("Content-Security-Policy header is missing")
			}
			if cacheControl := result.Header.Get("Cache-Control"); cacheControl != test.cacheControl {
				t.Errorf("Cache-Control = %q, want %q", cacheControl, test.cacheControl)
			}
		})
	}
}

func TestHandlerRejectsUnknownPathAndMutation(t *testing.T) {
	t.Parallel()

	handler := Handler()

	notFound := httptest.NewRecorder()
	handler.ServeHTTP(notFound, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if notFound.Code != http.StatusNotFound {
		t.Errorf("unknown path status = %d, want %d", notFound.Code, http.StatusNotFound)
	}

	methodNotAllowed := httptest.NewRecorder()
	handler.ServeHTTP(methodNotAllowed, httptest.NewRequest(http.MethodPost, "/", nil))
	if methodNotAllowed.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST status = %d, want %d", methodNotAllowed.Code, http.StatusMethodNotAllowed)
	}
	if allow := methodNotAllowed.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", allow, "GET, HEAD")
	}
}

func TestHandlerSupportsHead(t *testing.T) {
	t.Parallel()

	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodHead, "/", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.Len() != 0 {
		t.Errorf("HEAD response body length = %d, want 0", response.Body.Len())
	}
}

func TestDashboardRequestTimeoutAllowsLiveCollection(t *testing.T) {
	t.Parallel()

	script, err := staticFiles.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}

	match := regexp.MustCompile(`const requestTimeoutMilliseconds = ([0-9]+);`).FindSubmatch(script)
	if len(match) != 2 {
		t.Fatal("app.js does not define requestTimeoutMilliseconds as a numeric constant")
	}
	milliseconds, err := strconv.Atoi(string(match[1]))
	if err != nil {
		t.Fatalf("parse request timeout: %v", err)
	}

	const minimumLiveCollectionTimeout = 90 * time.Second
	const backendWriteTimeout = 120 * time.Second
	timeout := time.Duration(milliseconds) * time.Millisecond
	if timeout < minimumLiveCollectionTimeout {
		t.Errorf("dashboard request timeout = %s, want at least %s for live GitHub collection", timeout, minimumLiveCollectionTimeout)
	}
	if timeout >= backendWriteTimeout {
		t.Errorf("dashboard request timeout = %s, want less than backend write timeout %s", timeout, backendWriteTimeout)
	}
}

func TestRunURLPolicy(t *testing.T) {
	t.Parallel()

	script, err := staticFiles.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, guard := range []string{
		`allowed.protocol !== "https:"`,
		`allowed.pathname !== "/"`,
		`parsed.protocol !== "https:"`,
		`parsed.username`,
		`parsed.password`,
		`parsed.search`,
		`parsed.hash`,
		`parsed.origin !== allowed.origin`,
		`actionRunPathPattern.test(parsed.pathname)`,
	} {
		if !strings.Contains(string(script), guard) {
			t.Errorf("app.js URL policy is missing guard %q", guard)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Log("node is unavailable; URL policy runtime vectors were not executed")
		return
	}
	command := exec.Command(node, "testdata/app_test.js")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("URL policy runtime vectors failed: %v\n%s", err, output)
	}
}

func TestNeutralHealthStateHasDedicatedStyles(t *testing.T) {
	t.Parallel()

	styles, err := staticFiles.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		`.score-card.health--neutral`,
		`.score-badge--neutral`,
	} {
		if !strings.Contains(string(styles), selector) {
			t.Errorf("app.css is missing neutral health selector %q", selector)
		}
	}
}

func TestDashboardTriageSurfaceIsAccessibleAndResponsive(t *testing.T) {
	t.Parallel()

	index, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, guard := range []string{
		`<label for="repository-search">`,
		`<label for="repository-filter">`,
		`<label for="window-days">`,
		`id="filter-results" role="status" aria-live="polite"`,
		`id="demo-banner"`,
		`id="coverage-panel"`,
		`<details class="glossary-panel">`,
	} {
		if !strings.Contains(string(index), guard) {
			t.Errorf("index.html is missing accessibility/product guard %q", guard)
		}
	}

	script, err := staticFiles.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, guard := range []string{
		`toggle.setAttribute("aria-expanded", "false")`,
		`if (event.key === "Escape"`,
		`toggle.focus()`,
		`window.history.replaceState`,
		`slice(0, 20)`,
		`workflowRunLink(run.url || run.html_url, runURLOrigin, evidenceSource)`,
	} {
		if !strings.Contains(string(script), guard) {
			t.Errorf("app.js is missing interaction guard %q", guard)
		}
	}

	styles, err := staticFiles.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, guard := range []string{
		`min-width: 320px`,
		`@media (max-width: 390px)`,
		`@media (prefers-reduced-motion: reduce)`,
		`@media (prefers-contrast: more)`,
		`@media (forced-colors: active)`,
		`min-height: 44px`,
	} {
		if !strings.Contains(string(styles), guard) {
			t.Errorf("app.css is missing responsive/accessibility guard %q", guard)
		}
	}
}
