package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/akaitigo/pipe-pulse/internal/config"
	"github.com/akaitigo/pipe-pulse/internal/domain"
	githubclient "github.com/akaitigo/pipe-pulse/internal/github"
)

func TestSelectCollectorDemoNeverConstructsGitHubClient(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, time.August, 24, 12, 0, 0, 0, time.UTC)
	called := false
	selection, err := selectCollector(config.Config{
		Profile:          config.ProfileDemo,
		Repositories:     []string{"demo/repository"},
		GitHubToken:      "poison-token-that-demo-must-ignore",
		GitHubAPIURL:     "https://poison.invalid",
		GitHubAPIVersion: "not-a-version",
	}, func() time.Time { return fixedNow }, func(githubclient.Options) (githubCollector, error) {
		called = true
		return nil, errors.New("GitHub constructor must not run")
	})
	if err != nil {
		t.Fatalf("selectCollector() error = %v", err)
	}
	if called {
		t.Fatal("demo profile called the GitHub client constructor")
	}
	if selection.source != "fixture" || selection.runURLOrigin != "https://github.com" {
		t.Fatalf("selection = %#v", selection)
	}
	window := domain.PreviousObservationWindow(fixedNow.Add(time.Minute))
	result, err := selection.collector.ListWorkflowRuns(context.Background(), "demo/repository", window)
	if err != nil || len(result.Runs) == 0 {
		t.Fatalf("fixture ListWorkflowRuns() = %d runs, %v", len(result.Runs), err)
	}
}

func TestSelectCollectorPersonalConstructsGitHubClient(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, time.August, 24, 12, 0, 0, 0, time.UTC)
	fake := &fakeGitHubCollector{origin: "https://ghe.example"}
	configuration := config.Config{
		Profile:          config.ProfilePersonal,
		Repositories:     []string{"owner/repository"},
		GitHubToken:      "personal-token",
		GitHubAPIURL:     "https://ghe.example/api/v3",
		GitHubWebURL:     "https://ghe.example",
		GitHubAPIVersion: "2022-11-28",
	}
	var captured githubclient.Options
	calls := 0
	selection, err := selectCollector(configuration, func() time.Time { return fixedNow }, func(options githubclient.Options) (githubCollector, error) {
		calls++
		captured = options
		return fake, nil
	})
	if err != nil {
		t.Fatalf("selectCollector() error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("GitHub constructor calls = %d, want 1", calls)
	}
	if selection.collector != fake || selection.source != "github" || selection.runURLOrigin != fake.origin {
		t.Fatalf("selection = %#v", selection)
	}
	if captured.BaseURL != configuration.GitHubAPIURL || captured.WebURL != configuration.GitHubWebURL || captured.APIVersion != configuration.GitHubAPIVersion || captured.Token != configuration.GitHubToken {
		t.Fatalf("GitHub options = %#v", captured)
	}
	if captured.Now == nil || !captured.Now().Equal(fixedNow) {
		t.Fatal("GitHub client did not receive the runtime clock")
	}
}

func TestSelectCollectorPersonalRequiresFactory(t *testing.T) {
	t.Parallel()

	_, err := selectCollector(config.Config{Profile: config.ProfilePersonal}, time.Now, nil)
	if err == nil || !strings.Contains(err.Error(), "factory") {
		t.Fatalf("selectCollector() error = %v", err)
	}
}

func TestSelectCollectorPropagatesPersonalConstructorError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("invalid GitHub endpoint")
	_, err := selectCollector(config.Config{Profile: config.ProfilePersonal}, time.Now, func(githubclient.Options) (githubCollector, error) {
		return nil, sentinel
	})
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "personal GitHub collector") {
		t.Fatalf("selectCollector() error = %v", err)
	}
}

func TestSelectCollectorRejectsUnknownProfile(t *testing.T) {
	t.Parallel()

	_, err := selectCollector(config.Config{Profile: config.Profile("unknown")}, time.Now, nil)
	if err == nil || !strings.Contains(err.Error(), "unsupported runtime profile") {
		t.Fatalf("selectCollector() error = %v", err)
	}
}

type fakeGitHubCollector struct {
	origin string
}

func (collector *fakeGitHubCollector) ListWorkflowRuns(context.Context, string, domain.ObservationWindow) (domain.CollectionResult, error) {
	return domain.CollectionResult{}, nil
}

func (collector *fakeGitHubCollector) MaxRunsPerRepository() int {
	return 300
}

func (collector *fakeGitHubCollector) RunURLOrigin() string {
	return collector.origin
}
