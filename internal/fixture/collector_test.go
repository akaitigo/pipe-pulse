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
	first, err := collector.ListWorkflowRuns(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListWorkflowRuns() error = %v", err)
	}
	second, err := collector.ListWorkflowRuns(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("second ListWorkflowRuns() error = %v", err)
	}
	if len(first) != 8 || len(second) != 8 {
		t.Fatalf("fixture lengths = %d/%d, want 8/8", len(first), len(second))
	}
	for index := range first {
		if first[index] != second[index] {
			t.Fatalf("fixture changed at index %d", index)
		}
		if first[index].Repository != "owner/repo" || first[index].URL != "" {
			t.Fatalf("fixture run = %#v", first[index])
		}
	}
	summary := metrics.Calculate(first)
	if summary.TotalRuns != 7 || summary.FlakyRecoveries != 1 || summary.MTTRSeconds == nil {
		t.Fatalf("fixture metrics = %#v", summary)
	}
}

func TestCollectorHonorsCancelledContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewCollector(nil).ListWorkflowRuns(ctx, "owner/repo")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestFixtureEligibleStatuses(t *testing.T) {
	t.Parallel()
	runs, err := NewCollector(func() time.Time { return time.Unix(0, 0) }).ListWorkflowRuns(context.Background(), "owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range runs {
		if run.Status != domain.StatusCompleted {
			t.Fatalf("status = %q", run.Status)
		}
	}
}
