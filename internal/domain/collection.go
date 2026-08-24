package domain

import "time"

// ObservationPeriod is the fixed source window represented by one dashboard
// snapshot. The interval is half-open: From is included and To is excluded.
const ObservationPeriod = 90 * 24 * time.Hour

// ObservationWindow bounds collection independently of how long serial
// repository requests take.
type ObservationWindow struct {
	From time.Time
	To   time.Time
}

// PreviousObservationWindow returns the 90 days immediately preceding to.
func PreviousObservationWindow(to time.Time) ObservationWindow {
	to = to.UTC()
	return ObservationWindow{From: to.Add(-ObservationPeriod), To: to}
}

// ContainsCreatedAt reports whether a run belongs to this half-open window.
func (window ObservationWindow) ContainsCreatedAt(createdAt time.Time) bool {
	if createdAt.IsZero() {
		return false
	}
	createdAt = createdAt.UTC()
	return !createdAt.Before(window.From) && createdAt.Before(window.To)
}

// CollectionResult contains only accurately normalized workflow attempts.
// ListedRuns counts repository-list records before eligibility/window filtering;
// a rerun's additional attempt records therefore do not increment it.
type CollectionResult struct {
	Runs       []WorkflowRun
	ListedRuns int
	Truncated  bool
}
