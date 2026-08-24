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
		`window.history.pushState`,
		`lastGoodByWindow: new Map()`,
		`if (state.snapshot) render(state.snapshot)`,
		`state.snapshotWindowDays === requestedWindowDays`,
		`state.freshnessTimer = window.setTimeout(updateFreshness, 60000)`,
		`elements.repositorySearch.value = state.view.query`,
		`addEventListener("compositionstart"`,
		`addEventListener("compositionend"`,
		`if (state.searchComposing || event.isComposing) return`,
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

func TestDashboardIsJapaneseFirst(t *testing.T) {
	t.Parallel()

	indexBytes, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		t.Fatal(err)
	}
	index := string(indexBytes)
	for _, guard := range []string{
		`<html lang="ja">`,
		`<title>Pipe Pulse — CI の信頼性をひと目で確認</title>`,
		`<h1 class="sr-only">Pipe Pulse — CI の信頼性ダッシュボード</h1>`,
		`aria-label="全体の信頼性指標"`,
		`aria-label="runの結果を示す凡例"`,
		`fixture デモモード`,
		`GitHub リポジトリから取得した実データではありません`,
		`id="filter-help"`,
		`Flaky recovery`,
		`MTTR（平均復旧時間）`,
		`95パーセンタイル`,
		`workflow（ワークフロー）は、GitHub Actions で定義した一連の自動処理`,
		`attempt（試行）は、同じrunを再実行するたびに増える番号`,
		`最後に一度だけ丸めます`,
		`失敗系run（negative run）が0件の場合はflaky比率を0`,
		`集計対象run（eligible run）が0件の場合は「データなし」`,
	} {
		if !strings.Contains(index, guard) {
			t.Errorf("index.html is missing Japanese-first guard %q", guard)
		}
	}

	for _, untranslated := range []string{
		"Skip to dashboard",
		"Try again",
		"Fixture mode",
		"Collection confidence",
		"Success rate",
		"Passed, then",
		"No repositories",
		"Clear filters",
		"How Pipe Pulse calculates",
		"Read-only by design",
	} {
		if strings.Contains(index, untranslated) {
			t.Errorf("index.html exposes untranslated English UI copy %q", untranslated)
		}
	}

	japanese := regexp.MustCompile(`[ぁ-んァ-ヶ一-龠]`)
	for _, expression := range []string{`aria-label="([^"]+)"`, `title="([^"]+)"`, `placeholder="([^"]+)"`} {
		matches := regexp.MustCompile(expression).FindAllStringSubmatch(index, -1)
		if len(matches) == 0 {
			t.Errorf("index.html has no attributes matching %q", expression)
			continue
		}
		for _, match := range matches {
			if !japanese.MatchString(match[1]) {
				t.Errorf("user-facing attribute is not understandable Japanese: %q", match[1])
			}
		}
	}

	scriptBytes, err := staticFiles.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptBytes)
	for _, guard := range []string{
		`const messages = Object.freeze({`,
		`function t(key, variables)`,
		`new Intl.NumberFormat("ja-JP"`,
		`new Intl.DateTimeFormat("ja-JP"`,
		`timeZone: "Asia/Tokyo"`,
		`t("jstSuffix")`,
		`.normalize("NFKC")`,
		`.toLocaleLowerCase("ja-JP")`,
		`localizeCollectionWarning(warning)`,
	} {
		if !strings.Contains(script, guard) {
			t.Errorf("app.js is missing Japanese-first runtime guard %q", guard)
		}
	}

	for _, untranslated := range []string{
		"No data",
		"Unknown time",
		"Latest eligible run",
		"Collection failed",
		"View evidence",
		"Failures only",
		"Open workflow run",
		"Dashboard snapshot updated",
		"The API did not return",
	} {
		if strings.Contains(script, `"`+untranslated) {
			t.Errorf("app.js exposes untranslated English runtime copy %q", untranslated)
		}
	}

	catalogStart := strings.Index(script, "const messages = Object.freeze({")
	catalogEnd := strings.Index(script, "\n  function t(key, variables)")
	if catalogStart < 0 || catalogEnd <= catalogStart {
		t.Fatal("could not locate the Japanese message catalog")
	}
	catalog := script[catalogStart:catalogEnd]
	defined := make(map[string]bool)
	for _, match := range regexp.MustCompile(`(?m)^    ([A-Za-z][A-Za-z0-9]*):`).FindAllStringSubmatch(catalog, -1) {
		defined[match[1]] = true
	}
	for _, match := range regexp.MustCompile(`\bt\("([A-Za-z][A-Za-z0-9]*)"`).FindAllStringSubmatch(script, -1) {
		if !defined[match[1]] {
			t.Errorf("app.js references undefined translation key %q", match[1])
		}
	}

	stylesBytes, err := staticFiles.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	styles := string(stylesBytes)
	for _, guard := range []string{
		`"Hiragino Sans"`,
		`"Noto Sans JP"`,
		`line-break: strict`,
		`overflow-wrap: anywhere`,
		`.repo-name-copy strong`,
		`white-space: normal`,
		`content: "健全性"`,
		`content: "実行時間 p50 / p95"`,
	} {
		if !strings.Contains(styles, guard) {
			t.Errorf("app.css is missing Japanese/mobile guard %q", guard)
		}
	}
}
