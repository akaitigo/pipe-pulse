// Package domain contains the source-independent model used by Pipe Pulse.
package domain

import "time"

const (
	StatusCompleted          = "completed"
	ConclusionSuccess        = "success"
	ConclusionFailure        = "failure"
	ConclusionTimedOut       = "timed_out"
	ConclusionCancelled      = "cancelled"
	ConclusionStartupFailure = "startup_failure"
	ConclusionStale          = "stale"
	ConclusionActionRequired = "action_required"
	ConclusionNeutral        = "neutral"
	ConclusionSkipped        = "skipped"
)

// WorkflowRun is one completed attempt of a GitHub Actions workflow run.
// Attempts share RunID, WorkflowID, and HeadSHA, but have distinct Attempt values.
type WorkflowRun struct {
	Repository   string
	RunID        int64
	Attempt      int
	WorkflowID   int64
	WorkflowName string
	HeadSHA      string
	HeadBranch   string
	Event        string
	Status       string
	Conclusion   string
	CreatedAt    time.Time
	StartedAt    time.Time
	CompletedAt  time.Time
	URL          string
}

// Eligible reports whether this conclusion contributes to reliability metrics.
// Neutral and skipped runs are deliberately excluded rather than treated as failures.
func (r WorkflowRun) Eligible() bool {
	return r.Status == StatusCompleted && (r.Successful() || r.Negative())
}

// Successful reports whether the workflow attempt completed successfully.
func (r WorkflowRun) Successful() bool {
	return r.Conclusion == ConclusionSuccess
}

// Negative reports whether the conclusion represents an actionable unsuccessful run.
func (r WorkflowRun) Negative() bool {
	switch r.Conclusion {
	case ConclusionFailure,
		ConclusionTimedOut,
		ConclusionCancelled,
		ConclusionStartupFailure,
		ConclusionStale,
		ConclusionActionRequired:
		return true
	default:
		return false
	}
}

// DurationSeconds returns execution time, clamped to zero for incomplete or
// inconsistent timestamps returned by an upstream API.
func (r WorkflowRun) DurationSeconds() int64 {
	return elapsedSeconds(r.StartedAt, r.CompletedAt)
}

// QueueSeconds returns the time between creation and execution, clamped to zero.
func (r WorkflowRun) QueueSeconds() int64 {
	return elapsedSeconds(r.CreatedAt, r.StartedAt)
}

func elapsedSeconds(start, end time.Time) int64 {
	if start.IsZero() || end.IsZero() || end.Before(start) {
		return 0
	}
	return int64(end.Sub(start) / time.Second)
}
