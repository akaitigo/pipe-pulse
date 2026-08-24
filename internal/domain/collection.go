package domain

import "time"

const (
	// DefaultObservationWindowDays preserves the original dashboard window when
	// callers do not select a shorter view.
	DefaultObservationWindowDays = 90
	// ObservationPeriod is retained for compatibility with the original fixed
	// 90-day snapshot contract.
	ObservationPeriod = DefaultObservationWindowDays * 24 * time.Hour
)

// ObservationWindow bounds collection independently of how long serial
// repository requests take.
type ObservationWindow struct {
	From time.Time
	To   time.Time
}

// PreviousObservationWindow returns the 90 days immediately preceding to.
func PreviousObservationWindow(to time.Time) ObservationWindow {
	return PreviousObservationWindowForDays(to, DefaultObservationWindowDays)
}

// SupportedObservationWindowDays reports whether days is an API-supported
// rolling observation width.
func SupportedObservationWindowDays(days int) bool {
	switch days {
	case 7, 30, DefaultObservationWindowDays:
		return true
	default:
		return false
	}
}

// PreviousObservationWindowForDays returns a rolling days*24-hour interval
// immediately preceding to. Callers must first validate days with
// SupportedObservationWindowDays. Since both boundaries are normalized to UTC,
// the interval is stable across daylight-saving transitions.
func PreviousObservationWindowForDays(to time.Time, days int) ObservationWindow {
	to = to.UTC()
	return ObservationWindow{From: to.Add(-time.Duration(days) * 24 * time.Hour), To: to}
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
