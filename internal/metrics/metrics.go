// Package metrics calculates deterministic reliability statistics from workflow runs.
package metrics

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
)

// Summary contains metrics shared by repository and overall dashboard views.
type Summary struct {
	Score              int
	TotalRuns          int
	SuccessfulRuns     int
	FailedRuns         int
	SuccessRate        float64
	P50DurationSeconds int64
	P95DurationSeconds int64
	P50QueueSeconds    int64
	P95QueueSeconds    int64
	FlakyRecoveries    int
	MTTRSeconds        *int64
}

// Calculate computes a summary independent of input ordering.
func Calculate(runs []domain.WorkflowRun) Summary {
	eligible := make([]domain.WorkflowRun, 0, len(runs))
	for _, run := range runs {
		if run.Eligible() {
			eligible = append(eligible, run)
		}
	}

	if len(eligible) == 0 {
		return Summary{}
	}

	durations := make([]int64, 0, len(eligible))
	queues := make([]int64, 0, len(eligible))
	successes := 0
	negatives := 0
	for _, run := range eligible {
		durations = append(durations, run.DurationSeconds())
		queues = append(queues, run.QueueSeconds())
		if run.Successful() {
			successes++
		} else {
			negatives++
		}
	}

	successRate := float64(successes) / float64(len(eligible))
	flaky := flakyRecoveries(eligible)
	p95Queue := percentile(queues, 0.95)

	return Summary{
		Score:              reliabilityScore(successRate, flaky, negatives, p95Queue),
		TotalRuns:          len(eligible),
		SuccessfulRuns:     successes,
		FailedRuns:         negatives,
		SuccessRate:        successRate,
		P50DurationSeconds: percentile(durations, 0.50),
		P95DurationSeconds: percentile(durations, 0.95),
		P50QueueSeconds:    percentile(queues, 0.50),
		P95QueueSeconds:    p95Queue,
		FlakyRecoveries:    flaky,
		MTTRSeconds:        meanTimeToRecovery(eligible),
	}
}

// reliabilityScore intentionally uses a small, explainable model:
//   - 70 points reward successful eligible runs.
//   - 20 points reward failures that are not hidden by a successful re-run attempt.
//   - 10 points reward a p95 queue below ten minutes, decreasing linearly to zero.
//
// A repository with no eligible runs has score zero. The rounded result is clamped
// to 0..100 so future input changes cannot violate the API contract.
func reliabilityScore(successRate float64, flakyRecoveries, negativeRuns int, p95QueueSeconds int64) int {
	if successRate < 0 || successRate > 1 {
		successRate = min(max(successRate, 0), 1)
	}
	flakyRatio := 0.0
	if negativeRuns > 0 {
		flakyRatio = min(float64(flakyRecoveries)/float64(negativeRuns), 1)
	}
	queueRatio := min(max(float64(p95QueueSeconds)/600, 0), 1)
	score := int(math.Round(70*successRate + 20*(1-flakyRatio) + 10*(1-queueRatio)))
	return min(max(score, 0), 100)
}

// percentile implements the nearest-rank definition: ceil(p*n), one-indexed.
func percentile(values []int64, p float64) int64 {
	if len(values) == 0 {
		return 0
	}
	ordered := slices.Clone(values)
	slices.Sort(ordered)
	rank := int(math.Ceil(p * float64(len(ordered))))
	rank = min(max(rank, 1), len(ordered))
	return ordered[rank-1]
}

func flakyRecoveries(runs []domain.WorkflowRun) int {
	groups := make(map[string][]domain.WorkflowRun)
	for _, run := range runs {
		// A GitHub rerun preserves run_id. Separate workflow dispatches can share
		// workflow and commit, so those fields alone are not evidence of a retry.
		if run.RunID == 0 {
			continue
		}
		key := run.Repository + "\x00" + strconv.FormatInt(run.RunID, 10)
		groups[key] = append(groups[key], run)
	}

	count := 0
	for _, group := range groups {
		sortAttempts(group)
		sawNegative := false
		for _, run := range group {
			if run.Negative() {
				sawNegative = true
			}
			if sawNegative && run.Successful() {
				count++
				break
			}
		}
	}
	return count
}

func sortAttempts(runs []domain.WorkflowRun) {
	slices.SortFunc(runs, func(a, b domain.WorkflowRun) int {
		if c := cmp.Compare(a.Attempt, b.Attempt); c != 0 {
			return c
		}
		if c := a.CompletedAt.Compare(b.CompletedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.RunID, b.RunID)
	})
}

func meanTimeToRecovery(runs []domain.WorkflowRun) *int64 {
	groups := make(map[string][]domain.WorkflowRun)
	for _, run := range runs {
		groups[workflowKey(run)] = append(groups[workflowKey(run)], run)
	}

	recoveries := make([]int64, 0)
	for _, group := range groups {
		sortRuns(group)
		var episodeStart domain.WorkflowRun
		inFailureEpisode := false
		for _, run := range group {
			switch {
			case run.Negative() && !inFailureEpisode:
				episodeStart = run
				inFailureEpisode = true
			case run.Successful() && inFailureEpisode:
				recoveries = append(recoveries, elapsedCompletedSeconds(episodeStart, run))
				inFailureEpisode = false
			}
		}
	}
	if len(recoveries) == 0 {
		return nil
	}
	var sum int64
	for _, recovery := range recoveries {
		sum += recovery
	}
	mean := int64(math.Round(float64(sum) / float64(len(recoveries))))
	return &mean
}

func workflowKey(run domain.WorkflowRun) string {
	workflow := strconv.FormatInt(run.WorkflowID, 10)
	if run.WorkflowID == 0 {
		workflow = run.WorkflowName
	}
	// Recovery episodes are isolated by trigger and branch. A successful run on
	// another pull request or branch must not recover this run's failure.
	return run.Repository + "\x00" + workflow + "\x00" + run.Event + "\x00" + run.HeadBranch
}

func sortRuns(runs []domain.WorkflowRun) {
	slices.SortFunc(runs, func(a, b domain.WorkflowRun) int {
		if c := a.CompletedAt.Compare(b.CompletedAt); c != 0 {
			return c
		}
		if c := cmp.Compare(a.RunID, b.RunID); c != 0 {
			return c
		}
		return cmp.Compare(a.Attempt, b.Attempt)
	})
}

func elapsedCompletedSeconds(start, end domain.WorkflowRun) int64 {
	if start.CompletedAt.IsZero() || end.CompletedAt.IsZero() || end.CompletedAt.Before(start.CompletedAt) {
		return 0
	}
	return int64(end.CompletedAt.Sub(start.CompletedAt) / time.Second)
}
