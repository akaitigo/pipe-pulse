package config

import (
	"fmt"
	"reflect"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Parallel()
	got := Load(func(string) string { return "" })
	if got.Address != "127.0.0.1:8080" || got.GitHubAPIURL != "https://api.github.com" || got.GitHubWebURL != "" || got.GitHubAPIVersion != "2026-03-10" || got.GitHubToken != "" {
		t.Fatalf("defaults = %#v", got)
	}
	if !reflect.DeepEqual(got.Repositories, defaultRepositories) {
		t.Fatalf("repositories = %v, want %v", got.Repositories, defaultRepositories)
	}
	got.Repositories[0] = "mutated"
	if defaultRepositories[0] == "mutated" {
		t.Fatal("Load returned the package default backing array")
	}
}

func TestLoadOverridesAndNormalizesRepositories(t *testing.T) {
	t.Parallel()
	values := map[string]string{
		"PIPE_PULSE_ADDR":               " 127.0.0.1:9000 ",
		"PIPE_PULSE_REPOSITORIES":       " owner/one,owner/two, owner/one ,,",
		"GITHUB_TOKEN":                  " secret ",
		"PIPE_PULSE_GITHUB_API_URL":     " https://ghe.example/api/v3 ",
		"PIPE_PULSE_GITHUB_WEB_URL":     " https://ghe.example/ ",
		"PIPE_PULSE_GITHUB_API_VERSION": " 2022-11-28 ",
	}
	got := Load(func(key string) string { return values[key] })
	if got.Address != "127.0.0.1:9000" || got.GitHubToken != "secret" || got.GitHubAPIURL != "https://ghe.example/api/v3" || got.GitHubWebURL != "https://ghe.example/" || got.GitHubAPIVersion != "2022-11-28" {
		t.Fatalf("overrides = %#v", got)
	}
	want := []string{"owner/one", "owner/two"}
	if fmt.Sprint(got.Repositories) != fmt.Sprint(want) {
		t.Fatalf("repositories = %v, want %v", got.Repositories, want)
	}
}
