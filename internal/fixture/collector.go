// Package fixture supplies deterministic offline data for the explicit demo profile.
package fixture

import (
	"context"
	"hash/fnv"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
)

const fixtureMaxRuns = 8

// Collector returns deterministic-shaped sample data anchored to the current time.
type Collector struct {
	now func() time.Time
}

func NewCollector(now func() time.Time) *Collector {
	if now == nil {
		now = time.Now
	}
	return &Collector{now: now}
}

func (collector *Collector) ListWorkflowRuns(ctx context.Context, repository string, window domain.ObservationWindow) (domain.CollectionResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.CollectionResult{Runs: []domain.WorkflowRun{}}, err
	}
	anchor := collector.now().UTC().Truncate(time.Minute)
	baseID := stableID(repository) * 100
	run := func(runID int64, attempt int, workflow string, workflowID int64, sha, conclusion string, completedAgo, duration, queue time.Duration) domain.WorkflowRun {
		completed := anchor.Add(-completedAgo)
		started := completed.Add(-duration)
		return domain.WorkflowRun{
			Repository:   repository,
			RunID:        baseID + runID,
			Attempt:      attempt,
			WorkflowID:   workflowID,
			WorkflowName: workflow,
			HeadSHA:      sha,
			HeadBranch:   "main",
			Event:        "push",
			Status:       domain.StatusCompleted,
			Conclusion:   conclusion,
			CreatedAt:    started.Add(-queue),
			StartedAt:    started,
			CompletedAt:  completed,
			// Fixture run IDs are synthetic and must not deep-link to a real repository.
			URL: "",
		}
	}

	listed := []domain.WorkflowRun{
		run(8, 1, "CI", 1, "current", domain.ConclusionSuccess, 5*time.Minute, 160*time.Second, 7*time.Second),
		run(7, 1, "Lint", 2, "lint", domain.ConclusionSuccess, 20*time.Minute, 70*time.Second, 4*time.Second),
		run(6, 2, "CI", 1, "retry", domain.ConclusionSuccess, 45*time.Minute, 200*time.Second, 12*time.Second),
		run(6, 1, "CI", 1, "retry", domain.ConclusionFailure, 75*time.Minute, 110*time.Second, 15*time.Second),
		run(5, 1, "CI", 1, "previous", domain.ConclusionSuccess, 2*time.Hour, 145*time.Second, 6*time.Second),
		run(4, 1, "CI", 1, "recovered", domain.ConclusionSuccess, 3*time.Hour, 175*time.Second, 11*time.Second),
		run(3, 1, "CI", 1, "broken", domain.ConclusionFailure, 4*time.Hour, 130*time.Second, 18*time.Second),
		run(2, 1, "Docs", 3, "docs", domain.ConclusionSkipped, 5*time.Hour, 1*time.Second, 2*time.Second),
	}
	runs := make([]domain.WorkflowRun, 0, len(listed))
	listedRunIDs := make(map[int64]struct{}, len(listed))
	for _, workflowRun := range listed {
		listedRunIDs[workflowRun.RunID] = struct{}{}
		if window.ContainsCreatedAt(workflowRun.CreatedAt) {
			runs = append(runs, workflowRun)
		}
	}
	return domain.CollectionResult{Runs: runs, ListedRuns: len(listedRunIDs)}, nil
}

func (collector *Collector) MaxRunsPerRepository() int { return fixtureMaxRuns }

func stableID(value string) int64 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(value))
	return int64(hash.Sum32())
}
