package domain

import (
	"testing"
	"time"
)

func TestWorkflowRunClassification(t *testing.T) {
	t.Parallel()
	tests := []struct {
		conclusion string
		eligible   bool
		successful bool
		negative   bool
	}{
		{ConclusionSuccess, true, true, false},
		{ConclusionFailure, true, false, true},
		{ConclusionTimedOut, true, false, true},
		{ConclusionCancelled, true, false, true},
		{ConclusionStartupFailure, true, false, true},
		{ConclusionStale, true, false, true},
		{ConclusionActionRequired, true, false, true},
		{ConclusionNeutral, false, false, false},
		{ConclusionSkipped, false, false, false},
		{"", false, false, false},
	}
	for _, test := range tests {
		test := test
		t.Run(test.conclusion, func(t *testing.T) {
			t.Parallel()
			run := WorkflowRun{Status: StatusCompleted, Conclusion: test.conclusion}
			if got := run.Eligible(); got != test.eligible {
				t.Fatalf("Eligible() = %v, want %v", got, test.eligible)
			}
			if got := run.Successful(); got != test.successful {
				t.Fatalf("Successful() = %v, want %v", got, test.successful)
			}
			if got := run.Negative(); got != test.negative {
				t.Fatalf("Negative() = %v, want %v", got, test.negative)
			}
		})
	}
	if (WorkflowRun{Status: "in_progress", Conclusion: ConclusionSuccess}).Eligible() {
		t.Fatal("an in-progress success must not be eligible")
	}
}

func TestWorkflowRunDurationsClampInvalidTimestamps(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	valid := WorkflowRun{
		CreatedAt:   base,
		StartedAt:   base.Add(7*time.Second + 900*time.Millisecond),
		CompletedAt: base.Add(27*time.Second + 100*time.Millisecond),
	}
	if got := valid.QueueSeconds(); got != 7 {
		t.Fatalf("QueueSeconds() = %d, want 7", got)
	}
	if got := valid.DurationSeconds(); got != 19 {
		t.Fatalf("DurationSeconds() = %d, want 19", got)
	}

	invalid := WorkflowRun{CreatedAt: base, StartedAt: base.Add(-time.Second), CompletedAt: base.Add(-2 * time.Second)}
	if got := invalid.QueueSeconds(); got != 0 {
		t.Fatalf("invalid QueueSeconds() = %d, want 0", got)
	}
	if got := invalid.DurationSeconds(); got != 0 {
		t.Fatalf("invalid DurationSeconds() = %d, want 0", got)
	}
	if got := (WorkflowRun{}).DurationSeconds(); got != 0 {
		t.Fatalf("zero DurationSeconds() = %d, want 0", got)
	}
}
