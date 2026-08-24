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

func TestPreviousObservationWindowForDaysUsesRequestedUTCBoundaries(t *testing.T) {
	t.Parallel()

	location := time.FixedZone("offset", -7*60*60)
	to := time.Date(2026, time.August, 24, 3, 15, 0, 0, location)
	for _, days := range []int{7, 30, 90} {
		if !SupportedObservationWindowDays(days) {
			t.Errorf("SupportedObservationWindowDays(%d) = false", days)
		}
		window := PreviousObservationWindowForDays(to, days)
		wantTo := to.UTC()
		wantFrom := wantTo.Add(-time.Duration(days) * 24 * time.Hour)
		if window.From != wantFrom || window.To != wantTo || window.From.Location() != time.UTC || window.To.Location() != time.UTC {
			t.Errorf("%d-day window = %#v, want [%v,%v)", days, window, wantFrom, wantTo)
		}
		if !window.ContainsCreatedAt(wantFrom) || window.ContainsCreatedAt(wantTo) {
			t.Errorf("%d-day window is not half-open", days)
		}
	}
	if got, want := PreviousObservationWindowForDays(to, DefaultObservationWindowDays), PreviousObservationWindow(to); got != want {
		t.Fatalf("default window = %#v, compatibility window = %#v", got, want)
	}
	for _, days := range []int{-1, 0, 6, 8, 29, 31, 89, 91} {
		if SupportedObservationWindowDays(days) {
			t.Errorf("SupportedObservationWindowDays(%d) = true", days)
		}
	}
}
