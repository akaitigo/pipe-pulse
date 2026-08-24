package metrics

import (
	"math"
	"reflect"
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

	analysis := Analyze(runs)
	got := analysis.Summary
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
	breakdown := analysis.ScoreBreakdown
	if breakdown.EligibleRuns != 5 || breakdown.NegativeRuns != 3 || math.Abs(breakdown.SuccessPoints-28) > 1e-12 || math.Abs(breakdown.FlakyPoints-(40.0/3.0)) > 1e-12 || math.Abs(breakdown.QueuePoints-(119.0/12.0)) > 1e-12 {
		t.Fatalf("ScoreBreakdown = %#v", breakdown)
	}
	if analysis.OpenFailureEpisodes != 0 {
		t.Fatalf("OpenFailureEpisodes = %d, want 0", analysis.OpenFailureEpisodes)
	}

	reversed := make([]domain.WorkflowRun, len(runs))
	for index := range runs {
		reversed[len(runs)-1-index] = runs[index]
	}
	if second := Analyze(reversed); !reflect.DeepEqual(second, analysis) {
		t.Fatalf("result changed with input order: %#v versus %#v", analysis, second)
	}
}

func TestCalculateNoEligibleRuns(t *testing.T) {
	t.Parallel()
	got := Analyze([]domain.WorkflowRun{{Status: domain.StatusCompleted, Conclusion: domain.ConclusionNeutral}, {Status: domain.StatusCompleted, Conclusion: domain.ConclusionSkipped}})
	if got.Summary != (Summary{}) || got.ScoreBreakdown != (ScoreBreakdown{}) || got.OpenFailureEpisodes != 0 || len(got.flakyAttempts) != 0 {
		t.Fatalf("Analyze() = %#v, want zero analysis", got)
	}
}

func TestCalculateUnrecoveredFailureHasNullMTTR(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	got := Analyze([]domain.WorkflowRun{
		metricRun("owner/repo", 1, "broken", domain.ConclusionFailure, base, 20, 1),
		metricRun("owner/repo", 2, "still-broken", domain.ConclusionFailure, base.Add(time.Minute), 20, 1),
	})
	if got.Summary.MTTRSeconds != nil || got.OpenFailureEpisodes != 1 {
		t.Fatalf("failure analysis = %#v, want nil MTTR and one open episode", got)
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
	analysis := Analyze(runs)
	if got := analysis.Summary.FlakyRecoveries; got != 1 {
		t.Fatalf("FlakyRecoveries = %d, want 1", got)
	}
	if !analysis.IsFlakyRecovery(runs[1]) {
		t.Fatal("first successful attempt after failure was not marked as recovery")
	}
	if analysis.IsFlakyRecovery(runs[3]) {
		t.Fatal("second successful attempt was marked as another recovery")
	}
	if analysis.OpenFailureEpisodes != 0 {
		t.Fatalf("OpenFailureEpisodes = %d, want 0 after the final success", analysis.OpenFailureEpisodes)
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

	got := Analyze([]domain.WorkflowRun{failure, successOtherBranch, successOtherEvent})
	if got.Summary.MTTRSeconds != nil || got.OpenFailureEpisodes != 1 {
		t.Fatalf("failure analysis = %#v, want nil MTTR and one open episode across branch/event boundaries", got)
	}
}

func TestFailureEpisodeDoesNotCrossWorkflowBoundary(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	failure := metricRun("owner/repo", 1, "failure", domain.ConclusionFailure, base, 10, 1)
	success := metricRun("owner/repo", 2, "success", domain.ConclusionSuccess, base.Add(time.Minute), 10, 1)
	success.WorkflowID = 2
	success.WorkflowName = "Other"
	got := Analyze([]domain.WorkflowRun{success, failure})
	if got.Summary.MTTRSeconds != nil || got.OpenFailureEpisodes != 1 {
		t.Fatalf("failure analysis = %#v, want nil MTTR and one open episode across workflow boundary", got)
	}
}

func TestAnalyzeScoreQueuePenalty(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	perfect := metricRun("owner/repo", 1, "perfect", domain.ConclusionSuccess, base, 1, 0)
	if got := Analyze([]domain.WorkflowRun{perfect}); got.Summary.Score != 100 || got.ScoreBreakdown != (ScoreBreakdown{SuccessPoints: 70, FlakyPoints: 20, QueuePoints: 10, EligibleRuns: 1}) {
		t.Fatalf("perfect analysis = %#v", got)
	}
	queued := metricRun("owner/repo", 2, "queued", domain.ConclusionSuccess, base, 1, 600)
	if got := Analyze([]domain.WorkflowRun{queued}); got.Summary.Score != 90 || got.ScoreBreakdown.QueuePoints != 0 {
		t.Fatalf("ten-minute queue analysis = %#v", got)
	}
}

func TestAnalyzeOrdersEligibleAttemptsAndLatestDeterministically(t *testing.T) {
	t.Parallel()
	completed := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	lowerID := metricRun("owner/repo", 10, "lower", domain.ConclusionSuccess, completed, 1, 1)
	higherID := metricRun("owner/repo", 11, "higher", domain.ConclusionFailure, completed, 1, 1)
	higherAttempt := metricRun("owner/repo", 11, "higher", domain.ConclusionSuccess, completed, 1, 1)
	higherAttempt.Attempt = 2
	missingCompletion := metricRun("owner/repo", 999, "missing", domain.ConclusionFailure, time.Time{}, 1, 1)
	missingCompletion.CreatedAt = time.Time{}
	missingCompletion.StartedAt = time.Time{}

	got := Analyze([]domain.WorkflowRun{missingCompletion, lowerID, higherID, higherAttempt})
	if got.LatestEligible == nil || got.LatestEligible.RunID != 11 || got.LatestEligible.Attempt != 2 {
		t.Fatalf("LatestEligible = %#v", got.LatestEligible)
	}
	if len(got.EligibleAttempts) != 4 || got.EligibleAttempts[0].Attempt != 2 || got.EligibleAttempts[1].RunID != 11 || got.EligibleAttempts[2].RunID != 10 || got.EligibleAttempts[3].RunID != 999 || !got.EligibleAttempts[3].CompletedAt.IsZero() {
		t.Fatalf("EligibleAttempts = %#v", got.EligibleAttempts)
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
