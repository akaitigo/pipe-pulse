package fixture

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
	"github.com/akaitigo/pipe-pulse/internal/metrics"
)

func TestCollectorProvidesDeterministicUsefulDemo(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 24, 10, 0, 30, 0, time.UTC)
	collector := NewCollector(func() time.Time { return now })
	window := domain.PreviousObservationWindow(now)
	first, err := collector.ListWorkflowRuns(context.Background(), "owner/repo", window)
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	second, err := collector.ListWorkflowRuns(context.Background(), "owner/repo", window)
	if err != nil {
		t.Fatalf("second ListWorkflowRuns() error = %v", err)
	}
	if len(first.Runs) != 8 || len(second.Runs) != 8 || first.ListedRuns != 7 || second.ListedRuns != 7 || first.Truncated || second.Truncated || collector.MaxRunsPerRepository() != fixtureMaxRuns {
		t.Fatalf("fixture metadata = %#v / %#v", first, second)
	}
	if first.ListedRuns >= len(first.Runs) {
		t.Fatal("rerun attempts incorrectly increased fixture listed-runs coverage")
	}
	for index := range first.Runs {
		if first.Runs[index] != second.Runs[index] {
			t.Fatalf("fixture changed at index %d", index)
		}
		if first.Runs[index].Repository != "owner/repo" || first.Runs[index].URL != "" {
			t.Fatalf("fixture run = %#v", first.Runs[index])
		}
	}
	summary := metrics.Calculate(first.Runs)
	if summary.TotalRuns != 7 || summary.FlakyRecoveries != 1 || summary.MTTRSeconds == nil {
		t.Fatalf("fixture metrics = %#v", summary)
	}
}

func TestCollectorHonorsCancelledContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := NewCollector(nil).ListWorkflowRuns(ctx, "owner/repo", domain.PreviousObservationWindow(time.Now()))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if result.Runs == nil {
		t.Fatal("cancelled collection returned a nil runs slice")
	}
}

func TestFixtureEligibleStatuses(t *testing.T) {
	t.Parallel()
	now := time.Unix(0, 0)
	result, err := NewCollector(func() time.Time { return now }).ListWorkflowRuns(context.Background(), "owner/repo", domain.PreviousObservationWindow(now))
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range result.Runs {
		if run.Status != domain.StatusCompleted {
			t.Fatalf("status = %q", run.Status)
		}
	}
}

func TestCollectorFiltersToHalfOpenObservationWindow(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 10, 0, 30, 0, time.UTC)
	collector := NewCollector(func() time.Time { return now })
	// The latest fixture run is created a little over five minutes before the
	// minute-truncated anchor. Excluding that lower range should remove it while
	// preserving list coverage metadata.
	window := domain.ObservationWindow{
		From: now.Add(-4 * time.Minute),
		To:   now,
	}
	result, err := collector.ListWorkflowRuns(context.Background(), "owner/repo", window)
	if err != nil {
		t.Fatal(err)
	}
	if result.ListedRuns != 7 || len(result.Runs) != 0 || result.Runs == nil {
		t.Fatalf("filtered fixture = %#v", result)
	}
}
