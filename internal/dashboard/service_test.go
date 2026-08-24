package dashboard

import (
	"context"
	"errors"
	"fmt"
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
	if len(got.Repositories) != 1 || got.Repositories[0].FullName != "owner/good" {
		t.Fatalf("repositories = %#v", got.Repositories)
	}
	if got.Overall.TotalRuns != 2 || got.Repositories[0].TotalRuns != 2 {
		t.Fatalf("total runs = overall:%d repository:%d", got.Overall.TotalRuns, got.Repositories[0].TotalRuns)
	}
	if len(got.Warnings) != 1 || got.Warnings[0] != "owner/bad: rate limited" {
		t.Fatalf("warnings = %#v", got.Warnings)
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
	if repository.FullName != "owner/empty" || repository.TotalRuns != 0 || repository.Score != 0 || repository.Runs == nil || len(repository.Runs) != 0 {
		t.Fatalf("empty repository snapshot = %#v", repository)
	}
	if got.Overall.TotalRuns != 0 || len(got.Warnings) != 0 {
		t.Fatalf("overall/warnings = %#v/%#v", got.Overall, got.Warnings)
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

	got := repositorySnapshot("owner/repo", runs)
	if got.TotalRuns != 25 || len(got.Runs) != 20 {
		t.Fatalf("TotalRuns/Runs = %d/%d, want 25/20", got.TotalRuns, len(got.Runs))
	}
	if got.Runs[0].WorkflowName != "workflow-24" || got.Runs[19].WorkflowName != "workflow-5" {
		t.Fatalf("recent bounds = first:%q last:%q", got.Runs[0].WorkflowName, got.Runs[19].WorkflowName)
	}
	for _, run := range got.Runs {
		if run.Status == domain.ConclusionSkipped {
			t.Fatal("skipped run appeared in recent eligible runs")
		}
	}
}

func TestSnapshotReturnsNonNilEmptyArrays(t *testing.T) {
	t.Parallel()
	service := NewService(&stubCollector{}, nil, "fixture", "https://github.com", func() time.Time { return time.Time{} })
	got := service.Snapshot(context.Background())
	if got.Repositories == nil || got.Warnings == nil {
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
			snapshot := service.Snapshot(context.Background())
			if snapshot.Overall.TotalRuns != 1 {
				t.Errorf("TotalRuns = %d, want 1", snapshot.Overall.TotalRuns)
			}
		}()
	}
	close(start)
	wait.Wait()
	if got := collector.calls.Load(); got != 1 {
		t.Fatalf("collector calls = %d, want 1", got)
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

type stubCollector struct {
	runs   map[string][]domain.WorkflowRun
	errors map[string]error
	calls  []string
}

type countingCollector struct {
	calls atomic.Int32
	run   domain.WorkflowRun
}

func (collector *countingCollector) ListWorkflowRuns(ctx context.Context, _ string) ([]domain.WorkflowRun, error) {
	collector.calls.Add(1)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(20 * time.Millisecond):
		return []domain.WorkflowRun{collector.run}, nil
	}
}

func (collector *stubCollector) ListWorkflowRuns(_ context.Context, repository string) ([]domain.WorkflowRun, error) {
	collector.calls = append(collector.calls, repository)
	if err := collector.errors[repository]; err != nil {
		return collector.runs[repository], err
	}
	return collector.runs[repository], nil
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
