// Package dashboard assembles per-repository metrics into the public snapshot.
package dashboard

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
	"github.com/akaitigo/pipe-pulse/internal/metrics"
)

const (
	maxRecentRuns    = 20
	snapshotCacheTTL = time.Minute
)

// Collector is implemented by GitHub and fixture data sources.
type Collector interface {
	ListWorkflowRuns(context.Context, string) ([]domain.WorkflowRun, error)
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
	cachedAt     time.Time
	cached       *Snapshot
}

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
	}
}

// Snapshot collects all configured repositories. A repository error is isolated
// to a warning so other repositories remain useful.
func (service *Service) Snapshot(ctx context.Context) Snapshot {
	// Holding this mutex through collection provides a small singleflight: one
	// expensive GitHub refresh runs at a time, while concurrent/repeated local UI
	// requests reuse the one-minute snapshot.
	service.mu.Lock()
	defer service.mu.Unlock()
	now := service.now().UTC()
	if service.cached != nil {
		age := now.Sub(service.cachedAt)
		if age >= 0 && age < snapshotCacheTTL {
			return cloneSnapshot(*service.cached)
		}
	}

	snapshot := Snapshot{
		GeneratedAt:  now,
		Source:       service.source,
		RunURLOrigin: service.runURLOrigin,
		Repositories: make([]RepositorySnapshot, 0, len(service.repositories)),
		Warnings:     make([]string, 0),
	}
	allRuns := make([]domain.WorkflowRun, 0)
	for _, repository := range service.repositories {
		runs, err := service.collector.ListWorkflowRuns(ctx, repository)
		if err != nil {
			snapshot.Warnings = append(snapshot.Warnings, fmt.Sprintf("%s: %v", repository, err))
			// A collector may return bounded partial evidence together with a
			// warning. Only a failed collection with no evidence is omitted; a
			// successful empty repository remains visible with zero metrics.
			if len(runs) == 0 {
				continue
			}
		}
		allRuns = append(allRuns, runs...)
		snapshot.Repositories = append(snapshot.Repositories, repositorySnapshot(repository, runs))
	}
	snapshot.Overall = overallSnapshot(metrics.Calculate(allRuns))
	if ctx.Err() == nil {
		cached := cloneSnapshot(snapshot)
		service.cached = &cached
		// Start the TTL after collection so a slow first GitHub refresh still gets
		// a full minute of reuse once its response is ready.
		service.cachedAt = service.now().UTC()
	}
	return cloneSnapshot(snapshot)
}

// Snapshot is the response body for GET /api/v1/dashboard.
type Snapshot struct {
	GeneratedAt  time.Time            `json:"generated_at"`
	Source       string               `json:"source"`
	RunURLOrigin string               `json:"run_url_origin"`
	Overall      OverallSnapshot      `json:"overall"`
	Repositories []RepositorySnapshot `json:"repositories"`
	Warnings     []string             `json:"warnings"`
}

type OverallSnapshot struct {
	Score           int     `json:"score"`
	TotalRuns       int     `json:"total_runs"`
	SuccessRate     float64 `json:"success_rate"`
	FlakyRecoveries int     `json:"flaky_recoveries"`
}

type RepositorySnapshot struct {
	FullName           string        `json:"full_name"`
	Score              int           `json:"score"`
	TotalRuns          int           `json:"total_runs"`
	SuccessfulRuns     int           `json:"successful_runs"`
	FailedRuns         int           `json:"failed_runs"`
	SuccessRate        float64       `json:"success_rate"`
	P50DurationSeconds int64         `json:"p50_duration_seconds"`
	P95DurationSeconds int64         `json:"p95_duration_seconds"`
	P50QueueSeconds    int64         `json:"p50_queue_seconds"`
	P95QueueSeconds    int64         `json:"p95_queue_seconds"`
	FlakyRecoveries    int           `json:"flaky_recoveries"`
	MTTRSeconds        *int64        `json:"mttr_seconds"`
	Runs               []RunSnapshot `json:"runs"`
}

type RunSnapshot struct {
	WorkflowName    string    `json:"workflow_name"`
	Status          string    `json:"status"`
	StartedAt       time.Time `json:"started_at"`
	DurationSeconds int64     `json:"duration_seconds"`
	URL             string    `json:"url"`
}

func repositorySnapshot(repository string, runs []domain.WorkflowRun) RepositorySnapshot {
	summary := metrics.Calculate(runs)
	recent := make([]domain.WorkflowRun, 0, len(runs))
	for _, run := range runs {
		if run.Eligible() {
			recent = append(recent, run)
		}
	}
	slices.SortStableFunc(recent, func(left, right domain.WorkflowRun) int {
		if order := right.CompletedAt.Compare(left.CompletedAt); order != 0 {
			return order
		}
		if left.RunID < right.RunID {
			return 1
		}
		if left.RunID > right.RunID {
			return -1
		}
		return right.Attempt - left.Attempt
	})
	if len(recent) > maxRecentRuns {
		recent = recent[:maxRecentRuns]
	}
	runSnapshots := make([]RunSnapshot, 0, len(recent))
	for _, run := range recent {
		runSnapshots = append(runSnapshots, RunSnapshot{
			WorkflowName:    run.WorkflowName,
			Status:          run.Conclusion,
			StartedAt:       run.StartedAt,
			DurationSeconds: run.DurationSeconds(),
			URL:             run.URL,
		})
	}
	return RepositorySnapshot{
		FullName:           repository,
		Score:              summary.Score,
		TotalRuns:          summary.TotalRuns,
		SuccessfulRuns:     summary.SuccessfulRuns,
		FailedRuns:         summary.FailedRuns,
		SuccessRate:        summary.SuccessRate,
		P50DurationSeconds: summary.P50DurationSeconds,
		P95DurationSeconds: summary.P95DurationSeconds,
		P50QueueSeconds:    summary.P50QueueSeconds,
		P95QueueSeconds:    summary.P95QueueSeconds,
		FlakyRecoveries:    summary.FlakyRecoveries,
		MTTRSeconds:        summary.MTTRSeconds,
		Runs:               runSnapshots,
	}
}

func overallSnapshot(summary metrics.Summary) OverallSnapshot {
	return OverallSnapshot{
		Score:           summary.Score,
		TotalRuns:       summary.TotalRuns,
		SuccessRate:     summary.SuccessRate,
		FlakyRecoveries: summary.FlakyRecoveries,
	}
}

func cloneSnapshot(source Snapshot) Snapshot {
	clone := source
	clone.Warnings = slices.Clone(source.Warnings)
	clone.Repositories = make([]RepositorySnapshot, len(source.Repositories))
	for index, repository := range source.Repositories {
		clone.Repositories[index] = repository
		clone.Repositories[index].Runs = slices.Clone(repository.Runs)
		if repository.MTTRSeconds != nil {
			mttr := *repository.MTTRSeconds
			clone.Repositories[index].MTTRSeconds = &mttr
		}
	}
	return clone
}
