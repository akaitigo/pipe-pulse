package domain

import (
	"testing"
	"time"
)

func TestPreviousObservationWindowIsUTCHalfOpen(t *testing.T) {
	t.Parallel()

	location := time.FixedZone("offset", 9*60*60)
	to := time.Date(2026, time.August, 24, 19, 30, 0, 0, location)
	window := PreviousObservationWindow(to)
	wantTo := time.Date(2026, time.August, 24, 10, 30, 0, 0, time.UTC)
	if !window.To.Equal(wantTo) || !window.From.Equal(wantTo.Add(-ObservationPeriod)) || window.To.Location() != time.UTC || window.From.Location() != time.UTC {
		t.Fatalf("window = %#v", window)
	}
	if !window.ContainsCreatedAt(window.From) {
		t.Fatal("window must include its lower bound")
	}
	if !window.ContainsCreatedAt(window.To.Add(-time.Nanosecond)) {
		t.Fatal("window must include values immediately below its upper bound")
	}
	if window.ContainsCreatedAt(window.To) || window.ContainsCreatedAt(window.From.Add(-time.Nanosecond)) || window.ContainsCreatedAt(time.Time{}) {
		t.Fatal("window accepted an excluded timestamp")
	}
}
