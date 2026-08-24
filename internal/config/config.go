// Package config loads Pipe Pulse runtime configuration from environment values.
package config

import "strings"

const (
	defaultAddress    = "127.0.0.1:8080"
	defaultAPIURL     = "https://api.github.com"
	defaultAPIVersion = "2026-03-10"
)

var defaultRepositories = []string{
	"akaitigo/open-pos",
	"akaitigo/secure-mcp-gateway",
	"akaitigo/memory-palace",
}

type Config struct {
	Address          string
	Repositories     []string
	GitHubToken      string
	GitHubAPIURL     string
	GitHubWebURL     string
	GitHubAPIVersion string
}

// Load reads configuration using getenv, which is injectable for unit tests.
func Load(getenv func(string) string) Config {
	address := strings.TrimSpace(getenv("PIPE_PULSE_ADDR"))
	if address == "" {
		address = defaultAddress
	}
	apiURL := strings.TrimSpace(getenv("PIPE_PULSE_GITHUB_API_URL"))
	if apiURL == "" {
		apiURL = defaultAPIURL
	}
	apiVersion := strings.TrimSpace(getenv("PIPE_PULSE_GITHUB_API_VERSION"))
	if apiVersion == "" {
		apiVersion = defaultAPIVersion
	}
	repositories := parseRepositories(getenv("PIPE_PULSE_REPOSITORIES"))
	if len(repositories) == 0 {
		repositories = append([]string(nil), defaultRepositories...)
	}
	return Config{
		Address:          address,
		Repositories:     repositories,
		GitHubToken:      strings.TrimSpace(getenv("GITHUB_TOKEN")),
		GitHubAPIURL:     apiURL,
		GitHubWebURL:     strings.TrimSpace(getenv("PIPE_PULSE_GITHUB_WEB_URL")),
		GitHubAPIVersion: apiVersion,
	}
}

func parseRepositories(value string) []string {
	repositories := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(value, ",") {
		repository := strings.TrimSpace(item)
		if repository == "" {
			continue
		}
		if _, exists := seen[repository]; exists {
			continue
		}
		seen[repository] = struct{}{}
		repositories = append(repositories, repository)
	}
	return repositories
}
