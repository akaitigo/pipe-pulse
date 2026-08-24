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

// ScoreBreakdown exposes every input and weighted component of the score.
type ScoreBreakdown struct {
	SuccessPoints float64
	FlakyPoints   float64
	QueuePoints   float64
	NegativeRuns  int
	EligibleRuns  int
}

// Analysis is the single calculation result consumed by dashboard views.
type Analysis struct {
	Summary             Summary
	ScoreBreakdown      ScoreBreakdown
	OpenFailureEpisodes int
	LatestEligible      *domain.WorkflowRun
	EligibleAttempts    []domain.WorkflowRun
	flakyAttempts       map[runAttemptKey]struct{}
}

type runAttemptKey struct {
	repository string
	runID      int64
	attempt    int
}

// Analyze computes summary metrics and their run-level evidence independent of
// input ordering.
func Analyze(runs []domain.WorkflowRun) Analysis {
	eligible := make([]domain.WorkflowRun, 0, len(runs))
	for _, run := range runs {
		if run.Eligible() {
			eligible = append(eligible, run)
		}
	}
	analysis := Analysis{flakyAttempts: make(map[runAttemptKey]struct{})}
	if len(eligible) == 0 {
		return analysis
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
	flakyAttempts := flakyRecoveryAttempts(eligible)
	p95Queue := percentile(queues, 0.95)
	mttr, openEpisodes := analyzeFailureEpisodes(eligible)
	breakdown := calculateScoreBreakdown(successRate, len(flakyAttempts), negatives, p95Queue, len(eligible))

	analysis.Summary = Summary{
		Score:              scoreFromBreakdown(breakdown),
		TotalRuns:          len(eligible),
		SuccessfulRuns:     successes,
		FailedRuns:         negatives,
		SuccessRate:        successRate,
		P50DurationSeconds: percentile(durations, 0.50),
		P95DurationSeconds: percentile(durations, 0.95),
		P50QueueSeconds:    percentile(queues, 0.50),
		P95QueueSeconds:    p95Queue,
		FlakyRecoveries:    len(flakyAttempts),
		MTTRSeconds:        mttr,
	}
	analysis.ScoreBreakdown = breakdown
	analysis.OpenFailureEpisodes = openEpisodes
	orderedEligible := slices.Clone(eligible)
	slices.SortFunc(orderedEligible, compareNewest)
	analysis.EligibleAttempts = orderedEligible
	latest := orderedEligible[0]
	analysis.LatestEligible = &latest
	analysis.flakyAttempts = flakyAttempts
	return analysis
}

// Calculate is retained for package compatibility and delegates all work to
// Analyze so metric definitions cannot diverge.
func Calculate(runs []domain.WorkflowRun) Summary {
	return Analyze(runs).Summary
}

// IsFlakyRecovery reports whether run is the first successful attempt after a
// negative attempt for its repository and GitHub run ID.
func (analysis Analysis) IsFlakyRecovery(run domain.WorkflowRun) bool {
	if !run.Eligible() || !run.Successful() || run.RunID == 0 {
		return false
	}
	_, exists := analysis.flakyAttempts[runAttemptKey{repository: run.Repository, runID: run.RunID, attempt: normalizedAttempt(run.Attempt)}]
	return exists
}

// calculateScoreBreakdown keeps the score explainable: success contributes 70
// points, absence of flaky rerun recoveries contributes 20, and a p95 queue
// below ten minutes contributes up to 10. A scope with no eligible evidence has
// no implied reliability and therefore returns an all-zero breakdown.
func calculateScoreBreakdown(successRate float64, flakyRecoveries, negativeRuns int, p95QueueSeconds int64, eligibleRuns int) ScoreBreakdown {
	if eligibleRuns <= 0 {
		return ScoreBreakdown{}
	}
	successRate = min(max(successRate, 0), 1)
	flakyRatio := 0.0
	if negativeRuns > 0 {
		flakyRatio = min(max(float64(flakyRecoveries)/float64(negativeRuns), 0), 1)
	}
	queueRatio := min(max(float64(p95QueueSeconds)/600, 0), 1)
	return ScoreBreakdown{
		SuccessPoints: 70 * successRate,
		FlakyPoints:   20 * (1 - flakyRatio),
		QueuePoints:   10 * (1 - queueRatio),
		NegativeRuns:  max(negativeRuns, 0),
		EligibleRuns:  eligibleRuns,
	}
}

func scoreFromBreakdown(breakdown ScoreBreakdown) int {
	if breakdown.EligibleRuns == 0 {
		return 0
	}
	score := int(math.Round(breakdown.SuccessPoints + breakdown.FlakyPoints + breakdown.QueuePoints))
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

func flakyRecoveryAttempts(runs []domain.WorkflowRun) map[runAttemptKey]struct{} {
	groups := make(map[string][]domain.WorkflowRun)
	for _, run := range runs {
		if run.RunID == 0 {
			continue
		}
		key := run.Repository + "\x00" + strconv.FormatInt(run.RunID, 10)
		groups[key] = append(groups[key], run)
	}

	recoveries := make(map[runAttemptKey]struct{})
	for _, group := range groups {
		sortAttempts(group)
		sawNegative := false
		for _, run := range group {
			if run.Negative() {
				sawNegative = true
				continue
			}
			if sawNegative && run.Successful() {
				recoveries[runAttemptKey{repository: run.Repository, runID: run.RunID, attempt: normalizedAttempt(run.Attempt)}] = struct{}{}
				break
			}
		}
	}
	return recoveries
}

func normalizedAttempt(attempt int) int {
	if attempt <= 0 {
		return 1
	}
	return attempt
}

// compareNewest orders completed attempts newest first. Missing completion
// timestamps sort after real timestamps, then stable evidence fields remove any
// dependency on collector input order.
func compareNewest(a, b domain.WorkflowRun) int {
	if a.CompletedAt.IsZero() != b.CompletedAt.IsZero() {
		if a.CompletedAt.IsZero() {
			return 1
		}
		return -1
	}
	if c := b.CompletedAt.Compare(a.CompletedAt); c != 0 {
		return c
	}
	if c := cmp.Compare(b.RunID, a.RunID); c != 0 {
		return c
	}
	if c := cmp.Compare(normalizedAttempt(b.Attempt), normalizedAttempt(a.Attempt)); c != 0 {
		return c
	}
	if c := b.StartedAt.Compare(a.StartedAt); c != 0 {
		return c
	}
	if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
		return c
	}
	if c := cmp.Compare(b.WorkflowID, a.WorkflowID); c != 0 {
		return c
	}
	return -compareStableRunFields(a, b)
}

func sortAttempts(runs []domain.WorkflowRun) {
	slices.SortFunc(runs, func(a, b domain.WorkflowRun) int {
		if c := cmp.Compare(normalizedAttempt(a.Attempt), normalizedAttempt(b.Attempt)); c != 0 {
			return c
		}
		if c := a.CompletedAt.Compare(b.CompletedAt); c != 0 {
			return c
		}
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Conclusion, b.Conclusion); c != 0 {
			return c
		}
		return compareStableRunFields(a, b)
	})
}

func analyzeFailureEpisodes(runs []domain.WorkflowRun) (*int64, int) {
	groups := make(map[string][]domain.WorkflowRun)
	for _, run := range runs {
		groups[workflowKey(run)] = append(groups[workflowKey(run)], run)
	}

	recoveries := make([]int64, 0)
	openEpisodes := 0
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
		if inFailureEpisode {
			openEpisodes++
		}
	}
	if len(recoveries) == 0 {
		return nil, openEpisodes
	}
	var sum int64
	for _, recovery := range recoveries {
		sum += recovery
	}
	mean := int64(math.Round(float64(sum) / float64(len(recoveries))))
	return &mean, openEpisodes
}

func workflowKey(run domain.WorkflowRun) string {
	workflow := strconv.FormatInt(run.WorkflowID, 10)
	if run.WorkflowID == 0 {
		workflow = run.WorkflowName
	}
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
		if c := cmp.Compare(normalizedAttempt(a.Attempt), normalizedAttempt(b.Attempt)); c != 0 {
			return c
		}
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Conclusion, b.Conclusion); c != 0 {
			return c
		}
		return compareStableRunFields(a, b)
	})
}

func compareStableRunFields(a, b domain.WorkflowRun) int {
	comparisons := [][2]string{
		{a.Repository, b.Repository},
		{a.WorkflowName, b.WorkflowName},
		{a.Event, b.Event},
		{a.HeadBranch, b.HeadBranch},
		{a.HeadSHA, b.HeadSHA},
		{a.Status, b.Status},
		{a.URL, b.URL},
	}
	if c := cmp.Compare(a.WorkflowID, b.WorkflowID); c != 0 {
		return c
	}
	for _, values := range comparisons {
		if c := cmp.Compare(values[0], values[1]); c != 0 {
			return c
		}
	}
	return 0
}

func elapsedCompletedSeconds(start, end domain.WorkflowRun) int64 {
	if start.CompletedAt.IsZero() || end.CompletedAt.IsZero() || end.CompletedAt.Before(start.CompletedAt) {
		return 0
	}
	return int64(end.CompletedAt.Sub(start.CompletedAt) / time.Second)
}
