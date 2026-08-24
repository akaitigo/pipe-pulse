// Package dashboard assembles per-repository metrics into the public snapshot.
package dashboard

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
	"github.com/akaitigo/pipe-pulse/internal/metrics"
)

const (
	maxRecentRuns    = 20
	snapshotCacheTTL = time.Minute
)

// Collector is implemented by GitHub and fixture data sources. A single
// observation window is passed to every repository so serial collection cannot
// move the coverage boundary.
type Collector interface {
	ListWorkflowRuns(context.Context, string, domain.ObservationWindow) (domain.CollectionResult, error)
	MaxRunsPerRepository() int
}

// Service collects repositories serially. Serial collection intentionally limits
// pressure on GitHub's REST API and makes warning/result ordering deterministic.
type Service struct {
	collector    Collector
	repositories []string
	source       string
	runURLOrigin string
	now          func() time.Time
	mu           sync.Mutex
	cache        map[int]snapshotCacheEntry
}

type snapshotCacheEntry struct {
	cachedAt time.Time
	snapshot Snapshot
}

var errInvalidObservationWindowDays = errors.New("観測期間は 7、30、90 日のいずれかを指定してください")

// NewService constructs a dashboard service.
func NewService(collector Collector, repositories []string, source, runURLOrigin string, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{
		collector:    collector,
		repositories: slices.Clone(repositories),
		source:       source,
		runURLOrigin: runURLOrigin,
		now:          now,
		cache:        make(map[int]snapshotCacheEntry),
	}
}

// Snapshot collects all configured repositories. A repository error is isolated
// to a warning so other repositories remain useful. It retains the original
// 90-day behavior for callers that do not select a window.
func (service *Service) Snapshot(ctx context.Context) Snapshot {
	return service.snapshotForDays(ctx, domain.DefaultObservationWindowDays)
}

// SnapshotForDays collects a supported 7, 30, or 90-day observation window.
// Invalid selections fail before clocks, collectors, or caches are touched.
func (service *Service) SnapshotForDays(ctx context.Context, days int) (Snapshot, error) {
	if !domain.SupportedObservationWindowDays(days) {
		return Snapshot{}, errInvalidObservationWindowDays
	}
	return service.snapshotForDays(ctx, days), nil
}

func (service *Service) snapshotForDays(ctx context.Context, days int) Snapshot {
	// Holding this mutex through collection provides a small singleflight: one
	// expensive GitHub refresh runs at a time, while concurrent/repeated local UI
	// requests reuse the one-minute snapshot. Cache entries are partitioned by
	// observation window so one selection can never serve another's evidence.
	service.mu.Lock()
	defer service.mu.Unlock()
	rawStartedAt := service.now()
	if cached, exists := service.cache[days]; exists {
		// Keep raw clock values internally so production time.Time monotonic data
		// participates in Sub. A negative age from a wall-clock-only test clock is
		// a cache miss instead of pinning stale data until the clock catches up.
		age := rawStartedAt.Sub(cached.cachedAt)
		if age >= 0 && age < snapshotCacheTTL {
			return cloneSnapshot(cached.snapshot)
		}
	}
	startedAt := rawStartedAt.UTC()
	window := domain.PreviousObservationWindowForDays(startedAt, days)

	snapshot := Snapshot{
		Source:               service.source,
		RunURLOrigin:         service.runURLOrigin,
		Repositories:         make([]RepositorySnapshot, 0, len(service.repositories)),
		RepositoryCollection: make([]RepositoryCollectionSnapshot, 0, len(service.repositories)),
		Warnings:             make([]string, 0),
		Collection: CollectionSnapshot{
			StartedAt:              startedAt,
			ObservationFrom:        window.From,
			ObservationTo:          window.To,
			ObservationWindowDays:  days,
			ConfiguredRepositories: len(service.repositories),
			MaxRunsPerRepository:   max(service.collector.MaxRunsPerRepository(), 0),
		},
	}
	allRuns := make([]domain.WorkflowRun, 0)
	for _, repository := range service.repositories {
		result, err := service.collector.ListWorkflowRuns(ctx, repository, window)
		result.Runs = nonNilRuns(result.Runs)
		coverage := repositoryCoverage(repository, result, err)
		snapshot.RepositoryCollection = append(snapshot.RepositoryCollection, coverage)
		switch coverage.Status {
		case CollectionStatusComplete:
			snapshot.Collection.CompleteRepositories++
		case CollectionStatusPartial:
			snapshot.Collection.PartialRepositories++
		case CollectionStatusFailed:
			snapshot.Collection.FailedRepositories++
		}
		if coverage.Warning != nil {
			snapshot.Warnings = append(snapshot.Warnings, repository+": "+*coverage.Warning)
		}
		allRuns = append(allRuns, result.Runs...)
		// Failed repositories remain visible as zero snapshots. This preserves
		// configured-repository identity without polluting overall metrics.
		snapshot.Repositories = append(snapshot.Repositories, repositorySnapshot(repository, result.Runs, service.runURLOrigin))
	}
	snapshot.Overall = overallSnapshot(metrics.Analyze(allRuns))
	rawCompletedAt := service.now()
	completedAt := rawCompletedAt.UTC()
	if completedAt.Before(startedAt) {
		completedAt = startedAt
	}
	snapshot.GeneratedAt = completedAt
	snapshot.Collection.CompletedAt = completedAt
	snapshot.Collection.CacheExpiresAt = completedAt.Add(snapshotCacheTTL)
	if ctx.Err() == nil {
		if service.cache == nil {
			service.cache = make(map[int]snapshotCacheEntry)
		}
		service.cache[days] = snapshotCacheEntry{cachedAt: rawCompletedAt, snapshot: cloneSnapshot(snapshot)}
	}
	return cloneSnapshot(snapshot)
}

// Snapshot is the response body for GET /api/v1/dashboard.
type Snapshot struct {
	GeneratedAt          time.Time                      `json:"generated_at"`
	Source               string                         `json:"source"`
	RunURLOrigin         string                         `json:"run_url_origin"`
	Collection           CollectionSnapshot             `json:"collection"`
	RepositoryCollection []RepositoryCollectionSnapshot `json:"repository_collection"`
	Overall              OverallSnapshot                `json:"overall"`
	Repositories         []RepositorySnapshot           `json:"repositories"`
	Warnings             []string                       `json:"warnings"`
}

// CollectionSnapshot describes how much of the configured source was observed
// for this immutable response.
type CollectionSnapshot struct {
	StartedAt              time.Time `json:"started_at"`
	CompletedAt            time.Time `json:"completed_at"`
	ObservationFrom        time.Time `json:"observation_from"`
	ObservationTo          time.Time `json:"observation_to"`
	ObservationWindowDays  int       `json:"observation_window_days"`
	ConfiguredRepositories int       `json:"configured_repositories"`
	CompleteRepositories   int       `json:"complete_repositories"`
	PartialRepositories    int       `json:"partial_repositories"`
	FailedRepositories     int       `json:"failed_repositories"`
	MaxRunsPerRepository   int       `json:"max_runs_per_repository"`
	CacheExpiresAt         time.Time `json:"cache_expires_at"`
}

type CollectionStatus string

const (
	CollectionStatusComplete CollectionStatus = "complete"
	CollectionStatusPartial  CollectionStatus = "partial"
	CollectionStatusFailed   CollectionStatus = "failed"
)

type RepositoryCollectionSnapshot struct {
	FullName          string           `json:"full_name"`
	Status            CollectionStatus `json:"status"`
	ListedRuns        int              `json:"listed_runs"`
	EligibleRuns      int              `json:"eligible_runs"`
	Truncated         bool             `json:"truncated"`
	LatestCompletedAt *time.Time       `json:"latest_completed_at"`
	Warning           *string          `json:"warning"`
}

type OverallSnapshot struct {
	Score           int                    `json:"score"`
	TotalRuns       int                    `json:"total_runs"`
	SuccessRate     float64                `json:"success_rate"`
	FlakyRecoveries int                    `json:"flaky_recoveries"`
	ScoreBreakdown  ScoreBreakdownSnapshot `json:"score_breakdown"`
}

type ScoreBreakdownSnapshot struct {
	SuccessPoints float64 `json:"success_points"`
	FlakyPoints   float64 `json:"flaky_points"`
	QueuePoints   float64 `json:"queue_points"`
	NegativeRuns  int     `json:"negative_runs"`
	EligibleRuns  int     `json:"eligible_runs"`
}

type RepositorySnapshot struct {
	FullName                 string                 `json:"full_name"`
	Score                    int                    `json:"score"`
	ScoreBreakdown           ScoreBreakdownSnapshot `json:"score_breakdown"`
	TotalRuns                int                    `json:"total_runs"`
	SuccessfulRuns           int                    `json:"successful_runs"`
	FailedRuns               int                    `json:"failed_runs"`
	SuccessRate              float64                `json:"success_rate"`
	P50DurationSeconds       int64                  `json:"p50_duration_seconds"`
	P95DurationSeconds       int64                  `json:"p95_duration_seconds"`
	P50QueueSeconds          int64                  `json:"p50_queue_seconds"`
	P95QueueSeconds          int64                  `json:"p95_queue_seconds"`
	FlakyRecoveries          int                    `json:"flaky_recoveries"`
	MTTRSeconds              *int64                 `json:"mttr_seconds"`
	LatestEligibleConclusion *string                `json:"latest_eligible_conclusion"`
	LatestCompletedAt        *time.Time             `json:"latest_completed_at"`
	OpenFailureEpisodes      int                    `json:"open_failure_episodes"`
	Runs                     []RunSnapshot          `json:"runs"`
}

type RunSnapshot struct {
	RunID           string     `json:"run_id"`
	WorkflowID      string     `json:"workflow_id"`
	Attempt         int        `json:"attempt"`
	WorkflowName    string     `json:"workflow_name"`
	Conclusion      string     `json:"conclusion"`
	Status          string     `json:"status"`
	Event           string     `json:"event"`
	HeadBranch      string     `json:"head_branch"`
	HeadSHA         string     `json:"head_sha"`
	CreatedAt       *time.Time `json:"created_at"`
	StartedAt       *time.Time `json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at"`
	QueueSeconds    int64      `json:"queue_seconds"`
	DurationSeconds int64      `json:"duration_seconds"`
	IsFlakyRecovery bool       `json:"is_flaky_recovery"`
	URL             string     `json:"url"`
}

func repositorySnapshot(repository string, runs []domain.WorkflowRun, runURLOrigins ...string) RepositorySnapshot {
	runURLOrigin := ""
	if len(runURLOrigins) > 0 {
		runURLOrigin = runURLOrigins[0]
	}
	analysis := metrics.Analyze(runs)
	summary := analysis.Summary
	recent := analysis.EligibleAttempts
	if len(recent) > maxRecentRuns {
		recent = recent[:maxRecentRuns]
	}
	runSnapshots := make([]RunSnapshot, 0, len(recent))
	for _, run := range recent {
		runSnapshots = append(runSnapshots, RunSnapshot{
			RunID:           strconv.FormatInt(run.RunID, 10),
			WorkflowID:      strconv.FormatInt(run.WorkflowID, 10),
			Attempt:         max(run.Attempt, 1),
			WorkflowName:    run.WorkflowName,
			Conclusion:      run.Conclusion,
			Status:          run.Conclusion,
			Event:           run.Event,
			HeadBranch:      run.HeadBranch,
			HeadSHA:         shortSHA(run.HeadSHA),
			CreatedAt:       nullableUTCTime(run.CreatedAt),
			StartedAt:       nullableUTCTime(run.StartedAt),
			CompletedAt:     nullableUTCTime(run.CompletedAt),
			QueueSeconds:    run.QueueSeconds(),
			DurationSeconds: run.DurationSeconds(),
			IsFlakyRecovery: analysis.IsFlakyRecovery(run),
			URL:             safeRunURL(run, repository, runURLOrigin),
		})
	}
	snapshot := RepositorySnapshot{
		FullName:            repository,
		Score:               summary.Score,
		ScoreBreakdown:      scoreBreakdownSnapshot(analysis.ScoreBreakdown),
		TotalRuns:           summary.TotalRuns,
		SuccessfulRuns:      summary.SuccessfulRuns,
		FailedRuns:          summary.FailedRuns,
		SuccessRate:         summary.SuccessRate,
		P50DurationSeconds:  summary.P50DurationSeconds,
		P95DurationSeconds:  summary.P95DurationSeconds,
		P50QueueSeconds:     summary.P50QueueSeconds,
		P95QueueSeconds:     summary.P95QueueSeconds,
		FlakyRecoveries:     summary.FlakyRecoveries,
		MTTRSeconds:         summary.MTTRSeconds,
		OpenFailureEpisodes: analysis.OpenFailureEpisodes,
		Runs:                runSnapshots,
	}
	if analysis.LatestEligible != nil {
		conclusion := analysis.LatestEligible.Conclusion
		snapshot.LatestEligibleConclusion = &conclusion
		snapshot.LatestCompletedAt = nullableUTCTime(analysis.LatestEligible.CompletedAt)
	}
	return snapshot
}

func repositoryCoverage(repository string, result domain.CollectionResult, collectionErr error) RepositoryCollectionSnapshot {
	coverage := RepositoryCollectionSnapshot{
		FullName:     repository,
		Status:       CollectionStatusComplete,
		ListedRuns:   max(result.ListedRuns, 0),
		EligibleRuns: eligibleRunCount(result.Runs),
		Truncated:    result.Truncated,
	}
	for _, run := range result.Runs {
		if run.Status != domain.StatusCompleted || run.CompletedAt.IsZero() {
			continue
		}
		completedAt := run.CompletedAt.UTC()
		if coverage.LatestCompletedAt == nil || completedAt.After(*coverage.LatestCompletedAt) {
			coverage.LatestCompletedAt = timePointer(completedAt)
		}
	}
	if collectionErr != nil {
		warning := collectionErr.Error()
		coverage.Warning = &warning
		if len(result.Runs) == 0 {
			coverage.Status = CollectionStatusFailed
		} else {
			coverage.Status = CollectionStatusPartial
		}
		return coverage
	}
	if result.Truncated {
		warning := fmt.Sprintf("collection reached the %d-run repository limit", coverage.ListedRuns)
		coverage.Warning = &warning
		coverage.Status = CollectionStatusPartial
	}
	return coverage
}

func eligibleRunCount(runs []domain.WorkflowRun) int {
	count := 0
	for _, run := range runs {
		if run.Eligible() {
			count++
		}
	}
	return count
}

func nonNilRuns(runs []domain.WorkflowRun) []domain.WorkflowRun {
	if runs == nil {
		return []domain.WorkflowRun{}
	}
	return runs
}

func timePointer(value time.Time) *time.Time {
	return &value
}

func nullableUTCTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	value = value.UTC()
	return &value
}

func shortSHA(value string) string {
	characters := []rune(value)
	if len(characters) <= 7 {
		return value
	}
	return string(characters[:7])
}

func safeRunURL(run domain.WorkflowRun, repository, runURLOrigin string) string {
	if run.URL == "" || strings.TrimSpace(run.URL) != run.URL || strings.Contains(run.URL, "#") || run.RunID <= 0 {
		return ""
	}
	origin, ok := parseHTTPSOrigin(runURLOrigin)
	if !ok {
		return ""
	}
	candidate, err := url.Parse(run.URL)
	if err != nil || !sameHTTPSOrigin(origin, candidate) || candidate.User != nil || candidate.RawQuery != "" || candidate.ForceQuery || candidate.Fragment != "" || candidate.RawPath != "" {
		return ""
	}
	repositoryParts := strings.Split(repository, "/")
	pathParts := strings.Split(strings.TrimPrefix(candidate.Path, "/"), "/")
	if len(repositoryParts) != 2 || repositoryParts[0] == "" || repositoryParts[1] == "" || len(pathParts) < 5 {
		return ""
	}
	if !strings.EqualFold(pathParts[0], repositoryParts[0]) || !strings.EqualFold(pathParts[1], repositoryParts[1]) || pathParts[2] != "actions" || pathParts[3] != "runs" || pathParts[4] != strconv.FormatInt(run.RunID, 10) {
		return ""
	}
	attempt := max(run.Attempt, 1)
	switch len(pathParts) {
	case 5:
		if attempt > 1 {
			return ""
		}
	case 7:
		if pathParts[5] != "attempts" || pathParts[6] != strconv.Itoa(attempt) {
			return ""
		}
	default:
		return ""
	}
	return run.URL
}

func parseHTTPSOrigin(value string) (*url.URL, bool) {
	if value == "" || strings.TrimSpace(value) != value || strings.Contains(value, "#") {
		return nil, false
	}
	parsed, err := url.Parse(value)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return nil, false
	}
	if parsed.Hostname() == "" || effectivePort(parsed) == "" {
		return nil, false
	}
	return parsed, true
}

func sameHTTPSOrigin(expected, candidate *url.URL) bool {
	if expected == nil || candidate == nil || !strings.EqualFold(candidate.Scheme, "https") || candidate.Host == "" {
		return false
	}
	return strings.EqualFold(expected.Hostname(), candidate.Hostname()) && effectivePort(expected) == effectivePort(candidate)
}

func effectivePort(value *url.URL) string {
	port := value.Port()
	if port == "" {
		if strings.EqualFold(value.Scheme, "https") {
			return "443"
		}
		return ""
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return ""
	}
	return strconv.Itoa(number)
}

func scoreBreakdownSnapshot(breakdown metrics.ScoreBreakdown) ScoreBreakdownSnapshot {
	return ScoreBreakdownSnapshot{
		SuccessPoints: breakdown.SuccessPoints,
		FlakyPoints:   breakdown.FlakyPoints,
		QueuePoints:   breakdown.QueuePoints,
		NegativeRuns:  breakdown.NegativeRuns,
		EligibleRuns:  breakdown.EligibleRuns,
	}
}

func overallSnapshot(analysis metrics.Analysis) OverallSnapshot {
	summary := analysis.Summary
	return OverallSnapshot{
		Score:           summary.Score,
		TotalRuns:       summary.TotalRuns,
		SuccessRate:     summary.SuccessRate,
		FlakyRecoveries: summary.FlakyRecoveries,
		ScoreBreakdown:  scoreBreakdownSnapshot(analysis.ScoreBreakdown),
	}
}

func cloneSnapshot(source Snapshot) Snapshot {
	clone := source
	clone.Warnings = slices.Clone(source.Warnings)
	clone.RepositoryCollection = make([]RepositoryCollectionSnapshot, len(source.RepositoryCollection))
	for index, repository := range source.RepositoryCollection {
		clone.RepositoryCollection[index] = repository
		if repository.LatestCompletedAt != nil {
			latest := *repository.LatestCompletedAt
			clone.RepositoryCollection[index].LatestCompletedAt = &latest
		}
		if repository.Warning != nil {
			warning := *repository.Warning
			clone.RepositoryCollection[index].Warning = &warning
		}
	}
	clone.Repositories = make([]RepositorySnapshot, len(source.Repositories))
	for index, repository := range source.Repositories {
		clone.Repositories[index] = repository
		clone.Repositories[index].Runs = make([]RunSnapshot, len(repository.Runs))
		for runIndex, run := range repository.Runs {
			clone.Repositories[index].Runs[runIndex] = run
			clone.Repositories[index].Runs[runIndex].CreatedAt = cloneTimePointer(run.CreatedAt)
			clone.Repositories[index].Runs[runIndex].StartedAt = cloneTimePointer(run.StartedAt)
			clone.Repositories[index].Runs[runIndex].CompletedAt = cloneTimePointer(run.CompletedAt)
		}
		if repository.MTTRSeconds != nil {
			mttr := *repository.MTTRSeconds
			clone.Repositories[index].MTTRSeconds = &mttr
		}
		if repository.LatestEligibleConclusion != nil {
			conclusion := *repository.LatestEligibleConclusion
			clone.Repositories[index].LatestEligibleConclusion = &conclusion
		}
		clone.Repositories[index].LatestCompletedAt = cloneTimePointer(repository.LatestCompletedAt)
	}
	return clone
}

func cloneTimePointer(source *time.Time) *time.Time {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}
