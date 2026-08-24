// Package github provides a small read-only client for the GitHub Actions REST API.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
)

const (
	DefaultAPIURL          = "https://api.github.com"
	DefaultAPIVersion      = "2026-03-10"
	acceptHeader           = "application/vnd.github+json"
	userAgent              = "pipe-pulse/0.1"
	defaultMaxRuns         = 300
	defaultAttemptRequests = 50
	maxResponseBytes       = 8 << 20
	maxErrorBytes          = 4 << 10
)

var errCrossOriginRedirect = errors.New("GitHub redirect points to a different origin")

// Options configures a Client. MaxRuns and MaxAttemptRequests bound all
// collection work; requests are deliberately made serially to avoid secondary
// GitHub rate limits.
type Options struct {
	BaseURL            string
	WebURL             string
	APIVersion         string
	Token              string
	HTTPClient         *http.Client
	Now                func() time.Time
	MaxRuns            int
	MaxAttemptRequests int
	MaxPages           int
}

// Client reads completed GitHub Actions workflow runs.
type Client struct {
	baseURL            *url.URL
	runURLOrigin       string
	apiVersion         string
	token              string
	httpClient         *http.Client
	maxRuns            int
	maxAttemptRequests int
	maxPages           int
}

// NewClient constructs a client without performing network I/O.
func NewClient(options Options) (*Client, error) {
	base := strings.TrimSpace(options.BaseURL)
	if base == "" {
		base = DefaultAPIURL
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("parse GitHub API URL: %w", err)
	}
	if (!strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https")) || parsed.Host == "" || parsed.User != nil {
		return nil, errors.New("GitHub API URL must be an absolute HTTP(S) URL without credentials")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if options.Token != "" && parsed.Scheme == "http" {
		if !isLoopbackHost(parsed.Hostname()) {
			return nil, errors.New("GitHub token requires an HTTPS API URL unless the host is localhost or loopback")
		}
		if strings.TrimSpace(options.WebURL) == "" {
			return nil, errors.New("GitHub token with a loopback HTTP API requires an explicit HTTPS web URL")
		}
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	runURLOrigin, err := resolveRunURLOrigin(options.WebURL, parsed)
	if err != nil {
		return nil, err
	}
	if options.Token != "" && !strings.HasPrefix(runURLOrigin, "https://") {
		return nil, errors.New("GitHub token mode requires an HTTPS workflow-run origin")
	}
	apiVersion := strings.TrimSpace(options.APIVersion)
	if apiVersion == "" {
		apiVersion = DefaultAPIVersion
	}
	if parsedVersion, parseErr := time.Parse("2006-01-02", apiVersion); parseErr != nil || parsedVersion.Format("2006-01-02") != apiVersion {
		return nil, fmt.Errorf("GitHub API version %q must have YYYY-MM-DD form", apiVersion)
	}
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	// Copy the caller's client so installing a redirect guard does not mutate a
	// shared client. net/http evaluates CheckRedirect before sending the next
	// request, which prevents Authorization from reaching another origin.
	clientCopy := *httpClient
	callerRedirectPolicy := httpClient.CheckRedirect
	clientCopy.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if !sameOrigin(parsed, request.URL) {
			return errCrossOriginRedirect
		}
		if callerRedirectPolicy != nil {
			return callerRedirectPolicy(request, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	httpClient = &clientCopy
	maxRuns := options.MaxRuns
	if maxRuns <= 0 {
		maxRuns = defaultMaxRuns
	}
	maxAttemptRequests := options.MaxAttemptRequests
	if maxAttemptRequests <= 0 {
		maxAttemptRequests = defaultAttemptRequests
	}
	maxPages := options.MaxPages
	if maxPages <= 0 {
		// GitHub honors per_page=100. Two spare pages make the guard tolerant of
		// a short page while still bounding empty or adversarial pagination.
		maxPages = max(1, (maxRuns+99)/100+2)
	}

	return &Client{
		baseURL:            parsed,
		runURLOrigin:       runURLOrigin,
		apiVersion:         apiVersion,
		token:              options.Token,
		httpClient:         httpClient,
		maxRuns:            maxRuns,
		maxAttemptRequests: maxAttemptRequests,
		maxPages:           maxPages,
	}, nil
}

// RunURLOrigin returns the exact browser origin allowed for workflow-run links.
func (c *Client) RunURLOrigin() string {
	return c.runURLOrigin
}

// MaxRunsPerRepository returns the list-record cap applied to each collection.
func (c *Client) MaxRunsPerRepository() int {
	return c.maxRuns
}

// ListWorkflowRuns returns completed workflow attempts for owner/repository.
// Prior attempts of any re-run are fetched so metrics can observe intermediate
// recovery and failure states hidden by the list endpoint.
func (c *Client) ListWorkflowRuns(ctx context.Context, repository string, window domain.ObservationWindow) (domain.CollectionResult, error) {
	result := domain.CollectionResult{Runs: []domain.WorkflowRun{}}
	if window.From.IsZero() || window.To.IsZero() {
		return result, errors.New("observation window bounds must be non-zero")
	}
	if !window.From.Before(window.To) {
		return result, errors.New("observation window From must be before To")
	}
	window.From = window.From.UTC()
	window.To = window.To.UTC()
	owner, name, err := splitRepository(repository)
	if err != nil {
		return result, err
	}
	endpoint, err := url.JoinPath(c.baseURL.String(), "repos", owner, name, "actions", "runs")
	if err != nil {
		return result, fmt.Errorf("build workflow runs URL: %w", err)
	}
	first, err := url.Parse(endpoint)
	if err != nil {
		return result, fmt.Errorf("parse workflow runs URL: %w", err)
	}
	query := first.Query()
	query.Set("status", "completed")
	query.Set("per_page", strconv.Itoa(min(c.maxRuns, 100)))
	// GitHub's range syntax includes both endpoints. Keep the source query narrow,
	// then enforce the dashboard's half-open interval on raw created_at evidence.
	query.Set("created", window.From.UTC().Format(time.RFC3339)+".."+window.To.UTC().Format(time.RFC3339))
	first.RawQuery = query.Encode()

	listed, err := c.listPages(ctx, first)
	result.ListedRuns = listed.listedRuns
	result.Truncated = listed.truncated
	if err != nil {
		return result, fmt.Errorf("list %s workflow runs: %w", repository, err)
	}

	rawRuns := make([]apiWorkflowRun, 0, len(listed.runs))
	for _, raw := range listed.runs {
		createdAt, parseErr := parseTimestamp(raw.CreatedAt, "created_at")
		if parseErr != nil {
			return result, fmt.Errorf("decode %s run %d: %w", repository, raw.ID, parseErr)
		}
		if window.ContainsCreatedAt(createdAt) {
			rawRuns = append(rawRuns, raw)
		}
	}

	latestRuns := make([]apiWorkflowRun, len(rawRuns))
	copy(latestRuns, rawRuns)
	latestFetched := make([]bool, len(rawRuns))
	attemptRequests := 0
	omittedLatestAttempts := 0
	// Fetch every latest re-run attempt before spending the remaining budget on
	// history. The list endpoint mixes the original created_at with the latest
	// attempt's started/updated times, which would inflate queue duration.
	for index, raw := range rawRuns {
		if raw.RunAttempt <= 1 {
			continue
		}
		if attemptRequests >= c.maxAttemptRequests {
			// The list payload combines the original created_at with latest-attempt
			// timestamps. Exclude this rerun rather than publishing a false queue,
			// while retaining other accurately normalized runs as partial evidence.
			omittedLatestAttempts++
			continue
		}
		latest, fetchErr := c.getAttempt(ctx, owner, name, raw.ID, raw.RunAttempt)
		if fetchErr != nil {
			// Keep evidence whose timestamps are still trustworthy: every ordinary
			// first attempt plus reruns whose latest endpoint was already fetched.
			// Unfetched reruns and malformed records are deliberately omitted.
			result.Runs = normalizeAvailableLatestRuns(repository, rawRuns, latestRuns, latestFetched)
			return result, fmt.Errorf("get %s run %d attempt %d: %w", repository, raw.ID, raw.RunAttempt, fetchErr)
		}
		latestRuns[index] = latest
		latestFetched[index] = true
		attemptRequests++
	}

	runs := make([]domain.WorkflowRun, 0, len(rawRuns)+attemptRequests)
	omittedPriorAttempts := 0
	for index, raw := range rawRuns {
		if raw.RunAttempt > 1 && !latestFetched[index] {
			continue
		}
		// A re-run replaces its prior attempt in the list endpoint. Recover those
		// attempts, within a global request budget, so an intermediate recovery is
		// still visible even when a later attempt fails again.
		if latestFetched[index] {
			fetchedPriorAttempts := 0
			for attempt := 1; attempt < raw.RunAttempt && attemptRequests < c.maxAttemptRequests; attempt++ {
				prior, fetchErr := c.getAttempt(ctx, owner, name, raw.ID, attempt)
				if fetchErr != nil {
					result.Runs = runs
					return result, fmt.Errorf("get %s run %d attempt %d: %w", repository, raw.ID, attempt, fetchErr)
				}
				converted, convertErr := prior.toDomain(repository, true)
				if convertErr != nil {
					result.Runs = runs
					return result, fmt.Errorf("decode %s run %d attempt %d: %w", repository, raw.ID, attempt, convertErr)
				}
				runs = append(runs, converted)
				attemptRequests++
				fetchedPriorAttempts++
			}
			omittedPriorAttempts += raw.RunAttempt - 1 - fetchedPriorAttempts
		}

		converted, convertErr := latestRuns[index].toDomain(repository, latestFetched[index])
		if convertErr != nil {
			result.Runs = runs
			return result, fmt.Errorf("decode %s run %d: %w", repository, raw.ID, convertErr)
		}
		runs = append(runs, converted)
	}
	result.Runs = runs
	if omittedLatestAttempts > 0 || omittedPriorAttempts > 0 {
		return result, fmt.Errorf(
			"attempt request limit reached; omitted %d latest rerun attempts and %d prior attempts",
			omittedLatestAttempts,
			omittedPriorAttempts,
		)
	}
	return result, nil
}

func normalizeAvailableLatestRuns(repository string, rawRuns, latestRuns []apiWorkflowRun, latestFetched []bool) []domain.WorkflowRun {
	runs := make([]domain.WorkflowRun, 0, len(rawRuns))
	for index, raw := range rawRuns {
		if raw.RunAttempt > 1 && !latestFetched[index] {
			continue
		}
		converted, err := latestRuns[index].toDomain(repository, latestFetched[index])
		if err != nil {
			continue
		}
		runs = append(runs, converted)
	}
	return runs
}

type listedWorkflowRuns struct {
	runs       []apiWorkflowRun
	listedRuns int
	truncated  bool
}

func (c *Client) listPages(ctx context.Context, next *url.URL) (listedWorkflowRuns, error) {
	result := listedWorkflowRuns{runs: make([]apiWorkflowRun, 0, min(c.maxRuns, 100))}
	seen := make(map[string]struct{})
	pages := 0
	for next != nil {
		if pages >= c.maxPages {
			return result, fmt.Errorf("GitHub pagination exceeded %d pages", c.maxPages)
		}
		pageKey := next.String()
		if _, exists := seen[pageKey]; exists {
			return result, errors.New("GitHub pagination link cycle detected")
		}
		seen[pageKey] = struct{}{}
		pages++
		var page workflowRunsResponse
		response, err := c.getJSON(ctx, next, &page)
		if err != nil {
			return result, err
		}
		remaining := c.maxRuns - len(result.runs)
		if len(page.WorkflowRuns) > remaining {
			result.listedRuns += remaining
			result.runs = append(result.runs, page.WorkflowRuns[:remaining]...)
			result.truncated = true
			return result, nil
		}
		result.listedRuns += len(page.WorkflowRuns)
		result.runs = append(result.runs, page.WorkflowRuns...)
		next, err = nextURL(response.Request.URL, response.Header.Values("Link"))
		if err != nil {
			return result, errors.New(c.redact(err.Error()))
		}
		if next != nil && !sameOrigin(c.baseURL, next) {
			return result, errors.New("GitHub pagination link points to a different origin")
		}
		if len(result.runs) >= c.maxRuns {
			result.truncated = next != nil
			return result, nil
		}
	}
	return result, nil
}

func (c *Client) getAttempt(ctx context.Context, owner, repository string, runID int64, attempt int) (apiWorkflowRun, error) {
	endpoint, err := url.JoinPath(
		c.baseURL.String(),
		"repos", owner, repository, "actions", "runs",
		strconv.FormatInt(runID, 10), "attempts", strconv.Itoa(attempt),
	)
	if err != nil {
		return apiWorkflowRun{}, fmt.Errorf("build run attempt URL: %w", err)
	}
	target, err := url.Parse(endpoint)
	if err != nil {
		return apiWorkflowRun{}, fmt.Errorf("parse run attempt URL: %w", err)
	}
	var run apiWorkflowRun
	if _, err := c.getJSON(ctx, target, &run); err != nil {
		return apiWorkflowRun{}, err
	}
	if run.ID != 0 && run.ID != runID {
		return apiWorkflowRun{}, fmt.Errorf("attempt response run ID %d does not match requested run %d", run.ID, runID)
	}
	if run.RunAttempt != 0 && run.RunAttempt != attempt {
		return apiWorkflowRun{}, fmt.Errorf("attempt response number %d does not match requested attempt %d", run.RunAttempt, attempt)
	}
	run.ID = runID
	run.RunAttempt = attempt
	return run, nil
}

func (c *Client) getJSON(ctx context.Context, target *url.URL, destination any) (*http.Response, error) {
	if !sameOrigin(c.baseURL, target) {
		return nil, errors.New("refusing to send GitHub credentials to a different origin")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create GitHub request: %w", err)
	}
	request.Header.Set("Accept", acceptHeader)
	request.Header.Set("X-GitHub-Api-Version", c.apiVersion)
	request.Header.Set("User-Agent", userAgent)
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		// Do not format the request or its headers: they contain the token.
		return nil, errors.New("GitHub request failed: " + c.redact(err.Error()))
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBytes))
		message := strings.TrimSpace(string(body))
		message = c.redact(message)
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}
		return nil, fmt.Errorf("GitHub API returned %s: %s", response.Status, message)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read GitHub response: %w", err)
	}
	if len(body) > maxResponseBytes {
		return nil, errors.New("GitHub response exceeded size limit")
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return nil, fmt.Errorf("decode GitHub response: %w", err)
	}
	return response, nil
}

func (c *Client) redact(message string) string {
	if c.token == "" {
		return message
	}
	return strings.ReplaceAll(message, c.token, "[REDACTED]")
}

func splitRepository(repository string) (string, string, error) {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) != parts[0] || strings.TrimSpace(parts[1]) != parts[1] || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("repository %q must have owner/name form", repository)
	}
	if parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." {
		return "", "", fmt.Errorf("repository %q contains an invalid path segment", repository)
	}
	return parts[0], parts[1], nil
}

func sameOrigin(base, target *url.URL) bool {
	return strings.EqualFold(base.Scheme, target.Scheme) && strings.EqualFold(base.Host, target.Host) && target.User == nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address := net.ParseIP(host)
	return address != nil && address.IsLoopback()
}

func resolveRunURLOrigin(explicit string, apiURL *url.URL) (string, error) {
	value := strings.TrimSpace(explicit)
	if value != "" {
		parsed, err := url.Parse(value)
		if err != nil {
			return "", fmt.Errorf("parse GitHub web URL: %w", err)
		}
		if !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil || parsed.Opaque != "" {
			return "", errors.New("GitHub web URL must be an absolute HTTPS origin without credentials")
		}
		if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || strings.Contains(value, "#") {
			return "", errors.New("GitHub web URL must be origin-only without path, query, or fragment")
		}
		return canonicalOrigin("https", parsed), nil
	}

	if isDefaultGitHubAPI(apiURL) {
		return "https://github.com", nil
	}
	return canonicalOrigin(strings.ToLower(apiURL.Scheme), apiURL), nil
}

func canonicalOrigin(scheme string, parsed *url.URL) string {
	host := strings.ToLower(parsed.Hostname())
	port := parsed.Port()
	if port == "" || (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		return scheme + "://" + host
	}
	return scheme + "://" + net.JoinHostPort(host, port)
}

func isDefaultGitHubAPI(apiURL *url.URL) bool {
	if !strings.EqualFold(apiURL.Scheme, "https") || !strings.EqualFold(apiURL.Hostname(), "api.github.com") {
		return false
	}
	if port := apiURL.Port(); port != "" && port != "443" {
		return false
	}
	return apiURL.Path == "" || apiURL.Path == "/"
}

func nextURL(current *url.URL, linkHeaders []string) (*url.URL, error) {
	for _, header := range linkHeaders {
		for _, value := range splitLinkHeader(header) {
			left := strings.IndexByte(value, '<')
			right := strings.IndexByte(value, '>')
			if left < 0 || right <= left+1 || !hasNextRelation(value[right+1:]) {
				continue
			}
			parsed, err := url.Parse(value[left+1 : right])
			if err != nil {
				return nil, fmt.Errorf("parse GitHub pagination link: %w", err)
			}
			return current.ResolveReference(parsed), nil
		}
	}
	return nil, nil
}

func splitLinkHeader(header string) []string {
	var values []string
	start := 0
	inAngle := false
	for index, character := range header {
		switch character {
		case '<':
			inAngle = true
		case '>':
			inAngle = false
		case ',':
			if !inAngle {
				values = append(values, strings.TrimSpace(header[start:index]))
				start = index + 1
			}
		}
	}
	values = append(values, strings.TrimSpace(header[start:]))
	return values
}

func hasNextRelation(parameters string) bool {
	for _, parameter := range strings.Split(parameters, ";") {
		name, value, found := strings.Cut(strings.TrimSpace(parameter), "=")
		if !found || !strings.EqualFold(name, "rel") {
			continue
		}
		value = strings.Trim(value, "\"")
		for _, relation := range strings.Fields(value) {
			if strings.EqualFold(relation, "next") {
				return true
			}
		}
	}
	return false
}

type workflowRunsResponse struct {
	WorkflowRuns []apiWorkflowRun `json:"workflow_runs"`
}

type apiWorkflowRun struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	RunAttempt   int    `json:"run_attempt"`
	WorkflowID   int64  `json:"workflow_id"`
	HeadSHA      string `json:"head_sha"`
	HeadBranch   string `json:"head_branch"`
	Event        string `json:"event"`
	CreatedAt    string `json:"created_at"`
	RunStartedAt string `json:"run_started_at"`
	UpdatedAt    string `json:"updated_at"`
	HTMLURL      string `json:"html_url"`
}

func (run apiWorkflowRun) toDomain(repository string, attemptSpecificURL bool) (domain.WorkflowRun, error) {
	createdAt, err := parseTimestamp(run.CreatedAt, "created_at")
	if err != nil {
		return domain.WorkflowRun{}, err
	}
	startedAt := createdAt
	if run.RunStartedAt != "" {
		startedAt, err = parseTimestamp(run.RunStartedAt, "run_started_at")
		if err != nil {
			return domain.WorkflowRun{}, err
		}
	}
	completedAt := startedAt
	if run.UpdatedAt != "" {
		completedAt, err = parseTimestamp(run.UpdatedAt, "updated_at")
		if err != nil {
			return domain.WorkflowRun{}, err
		}
	}
	attempt := run.RunAttempt
	if attempt <= 0 {
		attempt = 1
	}
	return domain.WorkflowRun{
		Repository:   repository,
		RunID:        run.ID,
		Attempt:      attempt,
		WorkflowID:   run.WorkflowID,
		WorkflowName: run.Name,
		HeadSHA:      run.HeadSHA,
		HeadBranch:   run.HeadBranch,
		Event:        run.Event,
		Status:       run.Status,
		Conclusion:   run.Conclusion,
		CreatedAt:    createdAt,
		StartedAt:    startedAt,
		CompletedAt:  completedAt,
		URL:          workflowRunURL(run.HTMLURL, attempt, attemptSpecificURL),
	}, nil
}

func workflowRunURL(base string, attempt int, attemptSpecific bool) string {
	if !attemptSpecific || base == "" {
		return base
	}
	result, err := url.JoinPath(base, "attempts", strconv.Itoa(attempt))
	if err != nil {
		return base
	}
	return result
}

func parseTimestamp(value, field string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse %s: %w", field, err)
	}
	return parsed, nil
}
