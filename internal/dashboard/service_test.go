package dashboard

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/domain"
)

func TestSnapshotKeepsSuccessfulRepositoriesOnPartialFailure(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := &stubCollector{
		runs: map[string][]domain.WorkflowRun{
			"owner/good": {
				dashboardRun("owner/good", 1, domain.ConclusionFailure, now.Add(-2*time.Minute)),
				dashboardRun("owner/good", 2, domain.ConclusionSuccess, now.Add(-time.Minute)),
			},
		},
		errors: map[string]error{"owner/bad": errors.New("rate limited")},
	}
	service := NewService(collector, []string{"owner/good", "owner/bad"}, "github", "https://github.com", func() time.Time { return now })

	got := service.Snapshot(context.Background())
	if !got.GeneratedAt.Equal(now) || got.Source != "github" || got.RunURLOrigin != "https://github.com" {
		t.Fatalf("metadata = %v/%q/%q", got.GeneratedAt, got.Source, got.RunURLOrigin)
	}
	if len(got.Repositories) != 2 || got.Repositories[0].FullName != "owner/good" || got.Repositories[1].FullName != "owner/bad" || got.Repositories[1].TotalRuns != 0 {
		t.Fatalf("repositories = %#v", got.Repositories)
	}
	if got.Overall.TotalRuns != 2 || got.Repositories[0].TotalRuns != 2 {
		t.Fatalf("total runs = overall:%d repository:%d", got.Overall.TotalRuns, got.Repositories[0].TotalRuns)
	}
	if len(got.Warnings) != 1 || got.Warnings[0] != "owner/bad: rate limited" {
		t.Fatalf("warnings = %#v", got.Warnings)
	}
	if got.Collection.ConfiguredRepositories != 2 || got.Collection.CompleteRepositories != 1 || got.Collection.PartialRepositories != 0 || got.Collection.FailedRepositories != 1 || got.Collection.MaxRunsPerRepository != 300 {
		t.Fatalf("collection = %#v", got.Collection)
	}
	if len(got.RepositoryCollection) != 2 || got.RepositoryCollection[0].Status != CollectionStatusComplete || got.RepositoryCollection[1].Status != CollectionStatusFailed || got.RepositoryCollection[1].Warning == nil {
		t.Fatalf("repository collection = %#v", got.RepositoryCollection)
	}
	wantCalls := []string{"owner/good", "owner/bad"}
	if fmt.Sprint(collector.calls) != fmt.Sprint(wantCalls) {
		t.Fatalf("calls = %v, want %v", collector.calls, wantCalls)
	}
}

func TestSnapshotIncludesPartialRunsTogetherWithWarning(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := &stubCollector{
		runs: map[string][]domain.WorkflowRun{
			"owner/partial": {dashboardRun("owner/partial", 1, domain.ConclusionSuccess, now)},
		},
		errors: map[string]error{"owner/partial": errors.New("attempt request limit reached")},
	}
	service := NewService(collector, []string{"owner/partial"}, "github", "https://github.com", func() time.Time { return now })

	got := service.Snapshot(context.Background())
	if len(got.Repositories) != 1 || got.Repositories[0].FullName != "owner/partial" || got.Overall.TotalRuns != 1 {
		t.Fatalf("partial snapshot = %#v", got)
	}
	if len(got.Warnings) != 1 || got.Warnings[0] != "owner/partial: attempt request limit reached" {
		t.Fatalf("warnings = %#v", got.Warnings)
	}
	if got.Collection.PartialRepositories != 1 || got.RepositoryCollection[0].Status != CollectionStatusPartial || got.RepositoryCollection[0].ListedRuns != 1 || got.RepositoryCollection[0].EligibleRuns != 1 {
		t.Fatalf("partial collection = %#v / %#v", got.Collection, got.RepositoryCollection)
	}
}

func TestSnapshotIncludesSuccessfullyCollectedEmptyRepository(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{"owner/empty": nil}}
	service := NewService(collector, []string{"owner/empty"}, "github", "https://github.com", func() time.Time { return now })

	got := service.Snapshot(context.Background())
	if len(got.Repositories) != 1 {
		t.Fatalf("repositories = %#v, want one empty repository", got.Repositories)
	}
	repository := got.Repositories[0]
	if repository.FullName != "owner/empty" || repository.TotalRuns != 0 || repository.Score != 0 || repository.ScoreBreakdown != (ScoreBreakdownSnapshot{}) || repository.LatestEligibleConclusion != nil || repository.LatestCompletedAt != nil || repository.OpenFailureEpisodes != 0 || repository.Runs == nil || len(repository.Runs) != 0 {
		t.Fatalf("empty repository snapshot = %#v", repository)
	}
	if got.Overall.TotalRuns != 0 || len(got.Warnings) != 0 {
		t.Fatalf("overall/warnings = %#v/%#v", got.Overall, got.Warnings)
	}
	if got.RepositoryCollection[0].Status != CollectionStatusComplete || got.RepositoryCollection[0].ListedRuns != 0 || got.RepositoryCollection[0].EligibleRuns != 0 || got.RepositoryCollection[0].LatestCompletedAt != nil || got.RepositoryCollection[0].Warning != nil {
		t.Fatalf("empty repository collection = %#v", got.RepositoryCollection[0])
	}
}

func TestSnapshotMarksTruncatedRepositoryPartial(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	run := dashboardRun("owner/truncated", 1, domain.ConclusionSuccess, now.Add(-time.Minute))
	collector := &stubCollector{results: map[string]domain.CollectionResult{
		"owner/truncated": {Runs: []domain.WorkflowRun{run}, ListedRuns: 300, Truncated: true},
	}}
	service := NewService(collector, []string{"owner/truncated"}, "github", "https://github.com", func() time.Time { return now })

	got := service.Snapshot(context.Background())
	coverage := got.RepositoryCollection[0]
	if coverage.Status != CollectionStatusPartial || !coverage.Truncated || coverage.ListedRuns != 300 || coverage.Warning == nil {
		t.Fatalf("coverage = %#v", coverage)
	}
	if got.Collection.PartialRepositories != 1 || got.Collection.CompleteRepositories != 0 || got.Overall.TotalRuns != 1 {
		t.Fatalf("snapshot = %#v", got)
	}
}

func TestRepositoryCoverageSeparatesListedEligibleAndLatestCompleted(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	success := dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base.Add(-time.Minute))
	neutral := dashboardRun("owner/repo", 2, domain.ConclusionNeutral, base)
	inProgress := dashboardRun("owner/repo", 3, domain.ConclusionSuccess, base.Add(time.Minute))
	inProgress.Status = "in_progress"
	coverage := repositoryCoverage("owner/repo", domain.CollectionResult{
		Runs:       []domain.WorkflowRun{success, neutral, inProgress},
		ListedRuns: 2,
	}, nil)
	if coverage.ListedRuns != 2 || coverage.EligibleRuns != 1 || coverage.LatestCompletedAt == nil || !coverage.LatestCompletedAt.Equal(neutral.CompletedAt) || coverage.Warning != nil || coverage.Status != CollectionStatusComplete {
		t.Fatalf("coverage = %#v", coverage)
	}
	repository := repositorySnapshot("owner/repo", []domain.WorkflowRun{success, neutral}, "https://github.com")
	if repository.LatestEligibleConclusion == nil || *repository.LatestEligibleConclusion != domain.ConclusionSuccess || repository.LatestCompletedAt == nil || !repository.LatestCompletedAt.Equal(success.CompletedAt) {
		t.Fatalf("repository latest eligible = %#v, must remain distinct from coverage latest", repository)
	}
}

func TestSnapshotCollectionTimesAndObservationWindow(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, 8, 24, 10, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	completed := started.Add(12 * time.Second)
	clock := &sequenceClock{values: []time.Time{started, completed}}
	collector := &stubCollector{
		results: map[string]domain.CollectionResult{
			"owner/one": {ListedRuns: 2},
			"owner/two": {ListedRuns: 3},
		},
		maxRuns: 123,
	}
	service := NewService(collector, []string{"owner/one", "owner/two"}, "github", "https://github.com", clock.Now)

	got := service.Snapshot(context.Background())
	wantStarted := started.UTC()
	if !got.Collection.StartedAt.Equal(wantStarted) || got.Collection.StartedAt.Location() != time.UTC {
		t.Fatalf("StartedAt = %v", got.Collection.StartedAt)
	}
	if !got.Collection.CompletedAt.Equal(completed.UTC()) || !got.GeneratedAt.Equal(completed.UTC()) {
		t.Fatalf("completed/generated = %v/%v", got.Collection.CompletedAt, got.GeneratedAt)
	}
	if !got.Collection.ObservationTo.Equal(wantStarted) || !got.Collection.ObservationFrom.Equal(wantStarted.Add(-domain.ObservationPeriod)) {
		t.Fatalf("observation = %v..%v", got.Collection.ObservationFrom, got.Collection.ObservationTo)
	}
	if got.Collection.ObservationWindowDays != domain.DefaultObservationWindowDays || !got.Collection.CacheExpiresAt.Equal(completed.UTC().Add(snapshotCacheTTL)) || got.Collection.MaxRunsPerRepository != 123 {
		t.Fatalf("cache/max = %v/%d", got.Collection.CacheExpiresAt, got.Collection.MaxRunsPerRepository)
	}
	cached := service.cache[domain.DefaultObservationWindowDays]
	if cached.cachedAt != completed || cached.cachedAt == completed.UTC() {
		t.Fatalf("cachedAt = %#v, want unmodified raw completion %#v", cached.cachedAt, completed)
	}
	if len(collector.windows) != 2 || collector.windows[0] != collector.windows[1] || collector.windows[0].To != got.Collection.ObservationTo || collector.windows[0].From != got.Collection.ObservationFrom {
		t.Fatalf("collector windows = %#v", collector.windows)
	}
}

func TestSnapshotForDaysPassesSelectedHalfOpenWindowToCollector(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	for _, days := range []int{7, 30, 90} {
		days := days
		t.Run(fmt.Sprintf("%d_days", days), func(t *testing.T) {
			t.Parallel()
			collector := &stubCollector{runs: map[string][]domain.WorkflowRun{"owner/repo": nil}}
			service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return now })

			got, err := service.SnapshotForDays(context.Background(), days)
			if err != nil {
				t.Fatalf("SnapshotForDays() error = %v", err)
			}
			wantTo := now.UTC()
			wantFrom := wantTo.Add(-time.Duration(days) * 24 * time.Hour)
			if got.Collection.ObservationWindowDays != days || got.Collection.ObservationFrom != wantFrom || got.Collection.ObservationTo != wantTo {
				t.Fatalf("collection window = %#v, want %d [%v,%v)", got.Collection, days, wantFrom, wantTo)
			}
			if len(collector.windows) != 1 || collector.windows[0] != (domain.ObservationWindow{From: wantFrom, To: wantTo}) {
				t.Fatalf("collector windows = %#v", collector.windows)
			}
		})
	}
}

func TestSnapshotForDaysRejectsInvalidWindowBeforeCollection(t *testing.T) {
	t.Parallel()

	collector := &countingCollector{}
	var clockCalls atomic.Int32
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time {
		clockCalls.Add(1)
		return time.Now()
	})
	for _, days := range []int{-1, 0, 6, 8, 31, 89, 91} {
		if got, err := service.SnapshotForDays(context.Background(), days); !errors.Is(err, errInvalidObservationWindowDays) || !reflect.DeepEqual(got, Snapshot{}) {
			t.Errorf("SnapshotForDays(%d) = %#v, %v", days, got, err)
		}
	}
	if collector.calls.Load() != 0 || clockCalls.Load() != 0 || len(service.cache) != 0 {
		t.Fatalf("invalid windows touched runtime state: collector=%d clock=%d cache=%#v", collector.calls.Load(), clockCalls.Load(), service.cache)
	}
}

func TestSnapshotCacheIsPartitionedByWindowAndDefaultSharesNinetyDayEntry(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{
		"owner/repo": {dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base.Add(-time.Hour))},
	}}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return base })

	seven, err := service.SnapshotForDays(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	seven.Collection.ObservationFrom = time.Time{}
	seven.Repositories[0].Runs[0].Status = "mutated"
	sevenCached, err := service.SnapshotForDays(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	thirty, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	ninety := service.Snapshot(context.Background())
	ninetyCached, err := service.SnapshotForDays(context.Background(), 90)
	if err != nil {
		t.Fatal(err)
	}

	if len(collector.calls) != 3 || len(service.cache) != 3 {
		t.Fatalf("collections/cache entries = %d/%d, want 3/3", len(collector.calls), len(service.cache))
	}
	if sevenCached.Collection.ObservationWindowDays != 7 || sevenCached.Collection.ObservationFrom != base.Add(-7*24*time.Hour) || sevenCached.Repositories[0].Runs[0].Status != domain.ConclusionSuccess {
		t.Fatalf("seven-day cached snapshot = %#v", sevenCached)
	}
	if thirty.Collection.ObservationWindowDays != 30 || ninety.Collection.ObservationWindowDays != 90 || ninetyCached.Collection != ninety.Collection {
		t.Fatalf("partitioned windows = 30:%#v 90:%#v cached90:%#v", thirty.Collection, ninety.Collection, ninetyCached.Collection)
	}
	for index, days := range []int{7, 30, 90} {
		window := collector.windows[index]
		if window.To != base || window.From != base.Add(-time.Duration(days)*24*time.Hour) {
			t.Errorf("collector window %d = %#v", index, window)
		}
	}
}

func TestSnapshotCacheTTLExpiresEachWindowFromItsOwnCompletion(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	now := base
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{"owner/repo": nil}}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return now })
	seven, err := service.SnapshotForDays(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	now = base.Add(30 * time.Second)
	thirty, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	now = base.Add(snapshotCacheTTL)
	sevenRefreshed, err := service.SnapshotForDays(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	thirtyCached, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(collector.calls) != 3 {
		t.Fatalf("collector calls = %d, want initial 7/30 plus refreshed 7", len(collector.calls))
	}
	if seven.Collection.CompletedAt != base || sevenRefreshed.Collection.CompletedAt != base.Add(snapshotCacheTTL) {
		t.Fatalf("seven-day completion times = %v/%v", seven.Collection.CompletedAt, sevenRefreshed.Collection.CompletedAt)
	}
	if thirtyCached.Collection != thirty.Collection || thirtyCached.Collection.CompletedAt != base.Add(30*time.Second) {
		t.Fatalf("thirty-day cache timestamps changed: initial=%#v cached=%#v", thirty.Collection, thirtyCached.Collection)
	}
}

func TestRepositorySnapshotFiltersSortsAndBoundsRecentRuns(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	runs := make([]domain.WorkflowRun, 0, 26)
	for index := 0; index < 25; index++ {
		runs = append(runs, dashboardRun("owner/repo", int64(index), domain.ConclusionSuccess, base.Add(time.Duration(index)*time.Minute)))
	}
	skipped := dashboardRun("owner/repo", 99, domain.ConclusionSkipped, base.Add(30*time.Minute))
	runs = append(runs, skipped)

	got := repositorySnapshot("owner/repo", runs, "https://github.com")
	if got.TotalRuns != 25 || len(got.Runs) != 20 {
		t.Fatalf("TotalRuns/Runs = %d/%d, want 25/20", got.TotalRuns, len(got.Runs))
	}
	if got.Runs[0].WorkflowName != "workflow-24" || got.Runs[19].WorkflowName != "workflow-5" {
		t.Fatalf("recent bounds = first:%q last:%q", got.Runs[0].WorkflowName, got.Runs[19].WorkflowName)
	}
	for _, run := range got.Runs {
		if run.Status != run.Conclusion || run.Status == domain.ConclusionSkipped {
			t.Fatal("skipped run appeared in recent eligible runs")
		}
	}
	if got.LatestEligibleConclusion == nil || *got.LatestEligibleConclusion != domain.ConclusionSuccess || got.LatestCompletedAt == nil || !got.LatestCompletedAt.Equal(base.Add(24*time.Minute)) || got.ScoreBreakdown.EligibleRuns != 25 {
		t.Fatalf("latest/breakdown = %#v", got)
	}
}

func TestRepositorySnapshotExposesRunEvidenceAndDiagnostics(t *testing.T) {
	t.Parallel()
	location := time.FixedZone("JST", 9*60*60)
	base := time.Date(2026, 8, 24, 18, 0, 0, 0, location)
	const runID int64 = 9007199254740993
	const workflowID int64 = 9007199254740995
	failure := dashboardRun("owner/repo", runID, domain.ConclusionFailure, base.Add(-2*time.Minute))
	failure.WorkflowID = workflowID
	failure.WorkflowName = "CI"
	failure.Attempt = 1
	failure.HeadSHA = "abcdef1234567890"
	failure.URL = fmt.Sprintf("https://github.com/owner/repo/actions/runs/%d/attempts/1", runID)
	success := failure
	success.Attempt = 2
	success.Conclusion = domain.ConclusionSuccess
	success.CreatedAt = base.Add(-90 * time.Second)
	success.StartedAt = base.Add(-80 * time.Second)
	success.CompletedAt = base.Add(-time.Minute)
	success.URL = fmt.Sprintf("https://github.com/owner/repo/actions/runs/%d/attempts/2", runID)
	missing := dashboardRun("owner/repo", 42, domain.ConclusionFailure, time.Time{})
	missing.WorkflowID = 7
	missing.WorkflowName = "Missing timestamps"
	missing.HeadBranch = "missing"
	missing.CreatedAt = time.Time{}
	missing.StartedAt = time.Time{}
	missing.CompletedAt = time.Time{}
	missing.URL = ""

	got := repositorySnapshot("owner/repo", []domain.WorkflowRun{missing, success, failure}, "https://github.com")
	if got.LatestEligibleConclusion == nil || *got.LatestEligibleConclusion != domain.ConclusionSuccess || got.LatestCompletedAt == nil || !got.LatestCompletedAt.Equal(success.CompletedAt) || got.LatestCompletedAt.Location() != time.UTC {
		t.Fatalf("latest eligible = conclusion:%v completed:%v", got.LatestEligibleConclusion, got.LatestCompletedAt)
	}
	if got.OpenFailureEpisodes != 1 || got.ScoreBreakdown.EligibleRuns != 3 || got.ScoreBreakdown.NegativeRuns != 2 || got.FlakyRecoveries != 1 {
		t.Fatalf("diagnostics = %#v", got)
	}
	if len(got.Runs) != 3 {
		t.Fatalf("runs = %#v", got.Runs)
	}
	recovery := got.Runs[0]
	if recovery.RunID != "9007199254740993" || recovery.WorkflowID != "9007199254740995" || recovery.Attempt != 2 || recovery.WorkflowName != "CI" || recovery.Conclusion != domain.ConclusionSuccess || recovery.Status != recovery.Conclusion || recovery.Event != "push" || recovery.HeadBranch != "main" || recovery.HeadSHA != "abcdef1" || !recovery.IsFlakyRecovery {
		t.Fatalf("recovery evidence = %#v", recovery)
	}
	if recovery.CreatedAt == nil || recovery.StartedAt == nil || recovery.CompletedAt == nil || recovery.CreatedAt.Location() != time.UTC || recovery.StartedAt.Location() != time.UTC || recovery.CompletedAt.Location() != time.UTC || recovery.QueueSeconds != 10 || recovery.DurationSeconds != 20 || recovery.URL != success.URL {
		t.Fatalf("recovery timing/link = %#v", recovery)
	}
	missingEvidence := got.Runs[2]
	if missingEvidence.RunID != "42" || missingEvidence.CreatedAt != nil || missingEvidence.StartedAt != nil || missingEvidence.CompletedAt != nil || missingEvidence.QueueSeconds != 0 || missingEvidence.DurationSeconds != 0 || missingEvidence.URL != "" {
		t.Fatalf("missing timestamp evidence = %#v", missingEvidence)
	}
}

func TestRepositorySnapshotOrderingIsInputInvariant(t *testing.T) {
	t.Parallel()
	completed := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	lowerID := dashboardRun("owner/repo", 10, domain.ConclusionSuccess, completed)
	higherID := dashboardRun("owner/repo", 11, domain.ConclusionFailure, completed)
	higherAttempt := dashboardRun("owner/repo", 11, domain.ConclusionSuccess, completed)
	higherAttempt.Attempt = 2
	higherAttempt.URL = "https://github.com/owner/repo/actions/runs/11/attempts/2"
	primaryTieA := higherAttempt
	primaryTieA.WorkflowID = 2
	primaryTieA.WorkflowName = "Z"
	primaryTieB := higherAttempt
	primaryTieB.WorkflowID = 1
	primaryTieB.WorkflowName = "A"

	runs := []domain.WorkflowRun{lowerID, higherID, primaryTieB, primaryTieA}
	first := repositorySnapshot("owner/repo", runs, "https://github.com")
	slices := []domain.WorkflowRun{primaryTieA, primaryTieB, higherID, lowerID}
	second := repositorySnapshot("owner/repo", slices, "https://github.com")
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("snapshot changed with input order:\nfirst=%#v\nsecond=%#v", first, second)
	}
	wantOrder := []string{"2", "1", "1", "1"}
	gotOrder := make([]string, len(first.Runs))
	for index, run := range first.Runs {
		gotOrder[index] = run.WorkflowID
	}
	if !reflect.DeepEqual(gotOrder, wantOrder) || first.Runs[0].RunID != "11" || first.Runs[0].Attempt != 2 || first.Runs[2].RunID != "11" || first.Runs[2].Attempt != 1 || first.Runs[3].RunID != "10" {
		t.Fatalf("tie order = %#v", first.Runs)
	}
}

func TestSafeRunURLPolicy(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	run := dashboardRun("owner/repo", 123, domain.ConclusionSuccess, base)
	valid := []struct {
		url     string
		origin  string
		attempt int
	}{
		{url: "https://github.com/owner/repo/actions/runs/123", origin: "https://github.com", attempt: 1},
		{url: "https://github.com/owner/repo/actions/runs/123/attempts/1", origin: "https://github.com/", attempt: 1},
		{url: "https://GITHUB.com:443/OWNER/REPO/actions/runs/123/attempts/2", origin: "https://github.com", attempt: 2},
	}
	for _, test := range valid {
		testRun := run
		testRun.Attempt = test.attempt
		testRun.URL = test.url
		if got := safeRunURL(testRun, "owner/repo", test.origin); got != test.url {
			t.Errorf("safeRunURL(%q, %q) = %q", test.url, test.origin, got)
		}
	}

	unsafeURLs := []string{
		"http://github.com/owner/repo/actions/runs/123",
		"https://evil.example/owner/repo/actions/runs/123",
		"https://user@github.com/owner/repo/actions/runs/123",
		"https://github.com/owner/repo/actions/runs/123?token=x",
		"https://github.com/owner/repo/actions/runs/123?",
		"https://github.com/owner/repo/actions/runs/123#fragment",
		"https://github.com/owner/repo/actions/runs/123#",
		"https://github.com/owner%2Frepo/actions/runs/123",
		"https://github.com/owner/other/actions/runs/123",
		"https://github.com/owner/repo/actions/runs/999",
		"https://github.com/owner/repo/actions/runs/123/extra",
	}
	for _, value := range unsafeURLs {
		testRun := run
		testRun.URL = value
		if got := safeRunURL(testRun, "owner/repo", "https://github.com"); got != "" {
			t.Errorf("unsafe URL %q passed as %q", value, got)
		}
	}
	rerun := run
	rerun.Attempt = 2
	for _, value := range []string{
		"https://github.com/owner/repo/actions/runs/123",
		"https://github.com/owner/repo/actions/runs/123/attempts/1",
	} {
		rerun.URL = value
		if got := safeRunURL(rerun, "owner/repo", "https://github.com"); got != "" {
			t.Errorf("rerun URL %q passed as %q", value, got)
		}
	}

	run.URL = "https://github.com/owner/repo/actions/runs/123"
	for _, origin := range []string{
		"http://github.com",
		"https://github.com?",
		"https://github.com?x=1",
		"https://github.com#",
		"https://github.com/path",
		"https://user@github.com",
		"https://github.com:0",
		"https://github.com:65536",
		"https://github.com:https",
	} {
		if got := safeRunURL(run, "owner/repo", origin); got != "" {
			t.Errorf("unsafe origin %q passed URL as %q", origin, got)
		}
	}
}

func TestSnapshotReturnsNonNilEmptyArrays(t *testing.T) {
	t.Parallel()
	service := NewService(&stubCollector{}, nil, "fixture", "https://github.com", func() time.Time { return time.Time{} })
	got := service.Snapshot(context.Background())
	if got.Repositories == nil || got.RepositoryCollection == nil || got.Warnings == nil {
		t.Fatalf("empty slices must encode as arrays: %#v", got)
	}
}

func TestSnapshotOverallUsesCombinedRunsInsteadOfAveragingRepositories(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	busy := make([]domain.WorkflowRun, 0, 10)
	for index := 0; index < 9; index++ {
		busy = append(busy, dashboardRun("owner/busy", int64(index), domain.ConclusionSuccess, base.Add(time.Duration(index)*time.Minute)))
	}
	busy = append(busy, dashboardRun("owner/busy", 9, domain.ConclusionFailure, base.Add(9*time.Minute)))
	quiet := []domain.WorkflowRun{dashboardRun("owner/quiet", 10, domain.ConclusionFailure, base)}
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{
		"owner/busy":  busy,
		"owner/quiet": quiet,
	}}
	service := NewService(collector, []string{"owner/busy", "owner/quiet"}, "github", "https://github.com", func() time.Time { return base })

	got := service.Snapshot(context.Background())
	if got.Overall.TotalRuns != 11 {
		t.Fatalf("overall total = %d, want 11", got.Overall.TotalRuns)
	}
	wantRate := float64(9) / 11
	if got.Overall.SuccessRate != wantRate {
		t.Fatalf("overall success rate = %v, want %v", got.Overall.SuccessRate, wantRate)
	}
	if got.Overall.SuccessRate == (got.Repositories[0].SuccessRate+got.Repositories[1].SuccessRate)/2 {
		t.Fatal("overall rate was an unweighted repository average")
	}
}

func TestSnapshotCachesRepeatedAndConcurrentCollections(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	collector := &countingCollector{run: dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base)}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return base })

	const callers = 20
	start := make(chan struct{})
	var wait sync.WaitGroup
	wait.Add(callers)
	for range callers {
		go func() {
			defer wait.Done()
			<-start
			snapshot, err := service.SnapshotForDays(context.Background(), 7)
			if err != nil {
				t.Errorf("SnapshotForDays() error = %v", err)
				return
			}
			if snapshot.Overall.TotalRuns != 1 || snapshot.Collection.ObservationWindowDays != 7 {
				t.Errorf("snapshot = %#v, want one run over seven days", snapshot)
			}
		}()
	}
	close(start)
	wait.Wait()
	if got := collector.calls.Load(); got != 1 {
		t.Fatalf("collector calls = %d, want 1", got)
	}
}

func TestCancelledSelectedWindowIsNotCached(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	collector := &countingCollector{run: dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base)}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return base })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	first, err := service.SnapshotForDays(ctx, 30)
	if err != nil {
		t.Fatalf("SnapshotForDays() selection error = %v", err)
	}
	if first.Collection.ObservationWindowDays != 30 || len(service.cache) != 0 {
		t.Fatalf("cancelled snapshot/cache = %#v / %#v", first.Collection, service.cache)
	}
	second, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if collector.calls.Load() != 2 || second.Overall.TotalRuns != 1 || len(service.cache) != 1 {
		t.Fatalf("post-cancel refresh = calls:%d snapshot:%#v cache:%#v", collector.calls.Load(), second, service.cache)
	}
}

func TestSnapshotRefreshesAfterCacheTTL(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	now := base
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{
		"owner/repo": {dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base)},
	}}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return now })
	first := service.Snapshot(context.Background())
	first.Repositories[0].Runs[0].Status = "mutated"
	second := service.Snapshot(context.Background())
	if len(collector.calls) != 1 || second.Repositories[0].Runs[0].Status != domain.ConclusionSuccess {
		t.Fatalf("cache copy/calls = status:%q calls:%d", second.Repositories[0].Runs[0].Status, len(collector.calls))
	}
	now = base.Add(snapshotCacheTTL)
	third := service.Snapshot(context.Background())
	if len(collector.calls) != 2 || !third.GeneratedAt.Equal(now) {
		t.Fatalf("expired cache = generated:%v calls:%d", third.GeneratedAt, len(collector.calls))
	}
}

func TestSnapshotCacheKeepsTimesAndDeepCopiesCoverage(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	now := base
	run := dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base.Add(-time.Minute))
	collector := &stubCollector{
		results: map[string]domain.CollectionResult{"owner/repo": {Runs: []domain.WorkflowRun{run}, ListedRuns: 1}},
		errors:  map[string]error{"owner/repo": errors.New("partial evidence")},
	}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", func() time.Time { return now })

	first := service.Snapshot(context.Background())
	wantStarted := first.Collection.StartedAt
	wantCompleted := first.Collection.CompletedAt
	wantExpiry := first.Collection.CacheExpiresAt
	first.RepositoryCollection[0].LatestCompletedAt = timePointer(time.Time{})
	*first.RepositoryCollection[0].Warning = "mutated warning"
	first.Warnings[0] = "mutated top-level warning"
	first.Repositories[0].Runs[0].Status = "mutated"
	*first.Repositories[0].LatestEligibleConclusion = "mutated"
	first.Repositories[0].LatestCompletedAt = timePointer(time.Time{})
	first.Repositories[0].Runs[0].CreatedAt = timePointer(time.Time{})
	first.Repositories[0].Runs[0].StartedAt = timePointer(time.Time{})
	first.Repositories[0].Runs[0].CompletedAt = timePointer(time.Time{})
	now = base.Add(30 * time.Second)
	second := service.Snapshot(context.Background())
	if len(collector.calls) != 1 {
		t.Fatalf("collector calls = %d, want 1", len(collector.calls))
	}
	if second.Collection.StartedAt != wantStarted || second.Collection.CompletedAt != wantCompleted || second.Collection.CacheExpiresAt != wantExpiry {
		t.Fatalf("cached times changed: %#v", second.Collection)
	}
	if second.RepositoryCollection[0].LatestCompletedAt == nil || second.RepositoryCollection[0].LatestCompletedAt.IsZero() || second.RepositoryCollection[0].Warning == nil || *second.RepositoryCollection[0].Warning != "partial evidence" || second.Warnings[0] != "owner/repo: partial evidence" || second.Repositories[0].Runs[0].Status != domain.ConclusionSuccess || second.Repositories[0].LatestEligibleConclusion == nil || *second.Repositories[0].LatestEligibleConclusion != domain.ConclusionSuccess || second.Repositories[0].LatestCompletedAt == nil || second.Repositories[0].LatestCompletedAt.IsZero() || second.Repositories[0].Runs[0].CreatedAt == nil || second.Repositories[0].Runs[0].CreatedAt.IsZero() || second.Repositories[0].Runs[0].StartedAt == nil || second.Repositories[0].Runs[0].StartedAt.IsZero() || second.Repositories[0].Runs[0].CompletedAt == nil || second.Repositories[0].Runs[0].CompletedAt.IsZero() {
		t.Fatalf("cached snapshot was mutated: %#v", second)
	}
}

func TestSnapshotTreatsBackwardClockAsCacheMiss(t *testing.T) {
	t.Parallel()

	base := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	clock := &sequenceClock{values: []time.Time{base, base.Add(-time.Minute), base.Add(-2 * time.Minute)}}
	collector := &stubCollector{runs: map[string][]domain.WorkflowRun{
		"owner/repo": {dashboardRun("owner/repo", 1, domain.ConclusionSuccess, base.Add(-time.Hour))},
	}}
	service := NewService(collector, []string{"owner/repo"}, "github", "https://github.com", clock.Now)

	first, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.SnapshotForDays(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(collector.calls) != 2 {
		t.Fatalf("clock skew caused %d collections, want 2", len(collector.calls))
	}
	if first.Collection.ObservationWindowDays != 30 || first.Collection.CompletedAt != base || first.Collection.CacheExpiresAt != base.Add(snapshotCacheTTL) {
		t.Fatalf("clamped completion = %#v", first.Collection)
	}
	if second.Collection.StartedAt != base.Add(-2*time.Minute) || second.Collection.CompletedAt != base.Add(-2*time.Minute) || second.GeneratedAt != base.Add(-2*time.Minute) {
		t.Fatalf("refreshed collection = %#v / generated %v", second.Collection, second.GeneratedAt)
	}
	if second.Collection == first.Collection {
		t.Fatal("negative cache age reused the old collection")
	}
}

type stubCollector struct {
	runs    map[string][]domain.WorkflowRun
	results map[string]domain.CollectionResult
	errors  map[string]error
	calls   []string
	windows []domain.ObservationWindow
	maxRuns int
}

type countingCollector struct {
	calls atomic.Int32
	run   domain.WorkflowRun
}

func (collector *countingCollector) ListWorkflowRuns(ctx context.Context, _ string, _ domain.ObservationWindow) (domain.CollectionResult, error) {
	collector.calls.Add(1)
	select {
	case <-ctx.Done():
		return domain.CollectionResult{}, ctx.Err()
	case <-time.After(20 * time.Millisecond):
		return domain.CollectionResult{Runs: []domain.WorkflowRun{collector.run}, ListedRuns: 1}, nil
	}
}

func (collector *countingCollector) MaxRunsPerRepository() int { return 300 }

func (collector *stubCollector) ListWorkflowRuns(_ context.Context, repository string, window domain.ObservationWindow) (domain.CollectionResult, error) {
	collector.calls = append(collector.calls, repository)
	collector.windows = append(collector.windows, window)
	result := domain.CollectionResult{Runs: collector.runs[repository], ListedRuns: len(collector.runs[repository])}
	if configured, exists := collector.results[repository]; exists {
		result = configured
	}
	if err := collector.errors[repository]; err != nil {
		return result, err
	}
	return result, nil
}

func (collector *stubCollector) MaxRunsPerRepository() int {
	if collector.maxRuns > 0 {
		return collector.maxRuns
	}
	return 300
}

type sequenceClock struct {
	values []time.Time
	index  int
}

func (clock *sequenceClock) Now() time.Time {
	if clock.index >= len(clock.values) {
		return clock.values[len(clock.values)-1]
	}
	value := clock.values[clock.index]
	clock.index++
	return value
}

func dashboardRun(repository string, id int64, conclusion string, completed time.Time) domain.WorkflowRun {
	started := completed.Add(-time.Minute)
	return domain.WorkflowRun{
		Repository:   repository,
		RunID:        id,
		Attempt:      1,
		WorkflowID:   1,
		WorkflowName: fmt.Sprintf("workflow-%d", id),
		HeadSHA:      fmt.Sprintf("sha-%d", id),
		HeadBranch:   "main",
		Event:        "push",
		Status:       domain.StatusCompleted,
		Conclusion:   conclusion,
		CreatedAt:    started.Add(-time.Second),
		StartedAt:    started,
		CompletedAt:  completed,
		URL:          fmt.Sprintf("https://github.com/%s/actions/runs/%d", repository, id),
	}
}
