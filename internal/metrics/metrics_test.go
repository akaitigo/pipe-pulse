package metrics

import (
	"math"
	"testing"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
)

func TestCalculateDeterministicSummary(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	runs := []domain.WorkflowRun{
		metricRun("owner/repo", 5, "sha-4", domain.ConclusionSuccess, base.Add(300*time.Second), 50, 5),
		metricRun("owner/repo", 2, "retry", domain.ConclusionSuccess, base.Add(60*time.Second), 20, 2),
		metricRun("owner/repo", 4, "sha-3", domain.ConclusionFailure, base.Add(180*time.Second), 40, 4),
		metricRun("owner/repo", 1, "retry", domain.ConclusionFailure, base, 10, 1),
		metricRun("owner/repo", 3, "sha-2", domain.ConclusionFailure, base.Add(120*time.Second), 30, 3),
		metricRun("owner/repo", 6, "ignored", domain.ConclusionSkipped, base.Add(360*time.Second), 900, 900),
	}
	// The first failure and success are attempts of the same GitHub run.
	runs[1].RunID = runs[3].RunID
	runs[1].Attempt = 2

	got := Calculate(runs)
	if got.TotalRuns != 5 || got.SuccessfulRuns != 2 || got.FailedRuns != 3 {
		t.Fatalf("run counts = total:%d success:%d failed:%d, want 5/2/3", got.TotalRuns, got.SuccessfulRuns, got.FailedRuns)
	}
	if math.Abs(got.SuccessRate-0.4) > 1e-12 {
		t.Fatalf("SuccessRate = %v, want 0.4", got.SuccessRate)
	}
	if got.P50DurationSeconds != 30 || got.P95DurationSeconds != 50 {
		t.Fatalf("duration percentiles = %d/%d, want 30/50", got.P50DurationSeconds, got.P95DurationSeconds)
	}
	if got.P50QueueSeconds != 3 || got.P95QueueSeconds != 5 {
		t.Fatalf("queue percentiles = %d/%d, want 3/5", got.P50QueueSeconds, got.P95QueueSeconds)
	}
	if got.FlakyRecoveries != 1 {
		t.Fatalf("FlakyRecoveries = %d, want 1", got.FlakyRecoveries)
	}
	if got.MTTRSeconds == nil || *got.MTTRSeconds != 120 {
		t.Fatalf("MTTRSeconds = %v, want 120", got.MTTRSeconds)
	}
	if got.Score != 51 {
		t.Fatalf("Score = %d, want 51", got.Score)
	}

	reversed := make([]domain.WorkflowRun, len(runs))
	for index := range runs {
		reversed[len(runs)-1-index] = runs[index]
	}
	if second := Calculate(reversed); second.Score != got.Score || second.FlakyRecoveries != got.FlakyRecoveries || *second.MTTRSeconds != *got.MTTRSeconds {
		t.Fatalf("result changed with input order: %#v versus %#v", got, second)
	}
}

func TestCalculateNoEligibleRuns(t *testing.T) {
	t.Parallel()
	got := Calculate([]domain.WorkflowRun{{Conclusion: domain.ConclusionNeutral}, {Conclusion: domain.ConclusionSkipped}})
	if got != (Summary{}) {
		t.Fatalf("Calculate() = %#v, want zero summary", got)
	}
}

func TestCalculateUnrecoveredFailureHasNullMTTR(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	got := Calculate([]domain.WorkflowRun{
		metricRun("owner/repo", 1, "broken", domain.ConclusionFailure, base, 20, 1),
		metricRun("owner/repo", 2, "still-broken", domain.ConclusionFailure, base.Add(time.Minute), 20, 1),
	})
	if got.MTTRSeconds != nil {
		t.Fatalf("MTTRSeconds = %v, want nil", *got.MTTRSeconds)
	}
}

func TestCalculateDoesNotCrossRepositoryBoundary(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	runs := []domain.WorkflowRun{
		metricRun("owner/one", 1, "same-sha", domain.ConclusionFailure, base, 10, 1),
		metricRun("owner/two", 2, "same-sha", domain.ConclusionSuccess, base.Add(time.Minute), 10, 1),
	}
	got := Calculate(runs)
	if got.FlakyRecoveries != 0 {
		t.Fatalf("FlakyRecoveries = %d, want 0", got.FlakyRecoveries)
	}
	if got.MTTRSeconds != nil {
		t.Fatalf("MTTRSeconds = %v, want nil", *got.MTTRSeconds)
	}
}

func TestCalculateCountsFlakyGroupOnce(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	runs := []domain.WorkflowRun{
		metricRun("owner/repo", 1, "retry", domain.ConclusionFailure, base, 10, 1),
		metricRun("owner/repo", 2, "retry", domain.ConclusionSuccess, base.Add(time.Minute), 10, 1),
		metricRun("owner/repo", 3, "retry", domain.ConclusionFailure, base.Add(2*time.Minute), 10, 1),
		metricRun("owner/repo", 4, "retry", domain.ConclusionSuccess, base.Add(3*time.Minute), 10, 1),
	}
	for index := range runs {
		runs[index].RunID = 1
		runs[index].Attempt = index + 1
	}
	if got := Calculate(runs).FlakyRecoveries; got != 1 {
		t.Fatalf("FlakyRecoveries = %d, want 1", got)
	}
}

func TestCalculateDoesNotTreatSeparateRunsOnSameCommitAsFlaky(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	runs := []domain.WorkflowRun{
		metricRun("owner/repo", 1, "same-sha", domain.ConclusionFailure, base, 10, 1),
		metricRun("owner/repo", 2, "same-sha", domain.ConclusionSuccess, base.Add(time.Minute), 10, 1),
	}
	if got := Calculate(runs).FlakyRecoveries; got != 0 {
		t.Fatalf("FlakyRecoveries = %d, want 0 for separate run IDs", got)
	}
}

func TestFlakyRecoveryUsesAttemptOrder(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	failure := metricRun("owner/repo", 7, "retry", domain.ConclusionFailure, base.Add(time.Hour), 10, 1)
	failure.Attempt = 1
	success := metricRun("owner/repo", 7, "retry", domain.ConclusionSuccess, base, 10, 1)
	success.Attempt = 2
	if got := Calculate([]domain.WorkflowRun{success, failure}).FlakyRecoveries; got != 1 {
		t.Fatalf("FlakyRecoveries = %d, want 1 by attempt order", got)
	}
}

func TestMTTRDoesNotCrossBranchOrEvent(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	failure := metricRun("owner/repo", 1, "pr-a", domain.ConclusionFailure, base, 10, 1)
	failure.HeadBranch = "feature/a"
	failure.Event = "pull_request"
	successOtherBranch := metricRun("owner/repo", 2, "pr-b", domain.ConclusionSuccess, base.Add(time.Minute), 10, 1)
	successOtherBranch.HeadBranch = "feature/b"
	successOtherBranch.Event = "pull_request"
	successOtherEvent := metricRun("owner/repo", 3, "push", domain.ConclusionSuccess, base.Add(2*time.Minute), 10, 1)
	successOtherEvent.HeadBranch = "feature/a"
	successOtherEvent.Event = "push"

	got := Calculate([]domain.WorkflowRun{failure, successOtherBranch, successOtherEvent})
	if got.MTTRSeconds != nil {
		t.Fatalf("MTTRSeconds = %v, want nil across branch/event boundaries", *got.MTTRSeconds)
	}
}

func TestReliabilityScoreQueuePenaltyAndClamp(t *testing.T) {
	t.Parallel()
	if got := reliabilityScore(1, 0, 0, 0); got != 100 {
		t.Fatalf("perfect score = %d, want 100", got)
	}
	if got := reliabilityScore(1, 0, 0, 600); got != 90 {
		t.Fatalf("ten-minute queue score = %d, want 90", got)
	}
	if got := reliabilityScore(2, 0, 0, -1); got != 100 {
		t.Fatalf("clamped score = %d, want 100", got)
	}
	if got := reliabilityScore(-1, 100, 1, 10000); got != 0 {
		t.Fatalf("lower clamped score = %d, want 0", got)
	}
}

func TestPercentileNearestRank(t *testing.T) {
	t.Parallel()
	values := []int64{9, 1, 5, 3}
	if got := percentile(values, 0.50); got != 3 {
		t.Fatalf("p50 = %d, want 3", got)
	}
	if got := percentile(values, 0.95); got != 9 {
		t.Fatalf("p95 = %d, want 9", got)
	}
	if values[0] != 9 {
		t.Fatal("percentile mutated its input")
	}
}

func metricRun(repository string, id int64, sha, conclusion string, completed time.Time, duration, queue int64) domain.WorkflowRun {
	started := completed.Add(-time.Duration(duration) * time.Second)
	return domain.WorkflowRun{
		Repository:   repository,
		RunID:        id,
		Attempt:      1,
		WorkflowID:   1,
		WorkflowName: "CI",
		HeadSHA:      sha,
		HeadBranch:   "main",
		Event:        "push",
		Status:       domain.StatusCompleted,
		Conclusion:   conclusion,
		CreatedAt:    started.Add(-time.Duration(queue) * time.Second),
		StartedAt:    started,
		CompletedAt:  completed,
	}
}
