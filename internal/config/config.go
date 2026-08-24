// Package config loads and validates Pipe Pulse runtime configuration.
package config

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	defaultAddress         = "127.0.0.1:8080"
	containerAddress       = ":8080"
	defaultAPIURL          = "https://api.github.com"
	defaultAPIVersion      = "2026-03-10"
	defaultRefreshInterval = 5 * time.Minute
	defaultRefreshJitter   = 30 * time.Second
	defaultStaleAfter      = 15 * time.Minute
	// Trend comparisons need a current 90-day window and its preceding window.
	defaultRetentionDays = 180
	maxTokenBytes        = 16 << 10
)

var defaultRepositories = []string{
	"akaitigo/open-pos",
	"akaitigo/secure-mcp-gateway",
	"akaitigo/memory-palace",
}

// Profile selects a closed runtime mode. A missing profile is deliberately the
// offline demo; it never becomes personal merely because credentials exist.
type Profile string

const (
	ProfileDemo     Profile = "demo"
	ProfilePersonal Profile = "personal"
)

// Config is fully validated when returned by Load. Refresh and persistence
// fields are contracts for the background coordinator and store implemented by
// later issues; the demo profile must not use them for I/O.
type Config struct {
	Profile          Profile
	Address          string
	Container        bool
	Repositories     []string
	GitHubToken      string
	GitHubAPIURL     string
	GitHubWebURL     string
	GitHubAPIVersion string
	DatabasePath     string
	RefreshInterval  time.Duration
	RefreshJitter    time.Duration
	StaleAfter       time.Duration
	RetentionDays    int
}

// Load reads configuration through getenv and, for the personal profile, may
// read GITHUB_TOKEN_FILE. Token contents are never included in an error.
func Load(getenv func(string) string) (Config, error) {
	if getenv == nil {
		return Config{}, errors.New("configuration environment reader is nil")
	}

	profile, err := parseProfile(getenv("PIPE_PULSE_PROFILE"))
	if err != nil {
		return Config{}, err
	}
	container, err := parseContainer(getenv("PIPE_PULSE_CONTAINER"))
	if err != nil {
		return Config{}, err
	}
	address := strings.TrimSpace(getenv("PIPE_PULSE_ADDR"))
	if address == "" {
		if container {
			address = containerAddress
		} else {
			address = defaultAddress
		}
	}

	configuration := Config{
		Profile:          profile,
		Address:          address,
		Container:        container,
		GitHubAPIURL:     valueOrDefault(getenv("PIPE_PULSE_GITHUB_API_URL"), defaultAPIURL),
		GitHubWebURL:     strings.TrimSpace(getenv("PIPE_PULSE_GITHUB_WEB_URL")),
		GitHubAPIVersion: valueOrDefault(getenv("PIPE_PULSE_GITHUB_API_VERSION"), defaultAPIVersion),
		RefreshInterval:  defaultRefreshInterval,
		RefreshJitter:    defaultRefreshJitter,
		StaleAfter:       defaultStaleAfter,
		RetentionDays:    defaultRetentionDays,
	}

	if profile == ProfileDemo {
		if err := validateDemoSettings(getenv); err != nil {
			return Config{}, err
		}
		if err := validateAddress(address, container, false); err != nil {
			return Config{}, err
		}
		configuration.Repositories = append([]string(nil), defaultRepositories...)
		return configuration, nil
	}

	configuration.Repositories = parseRepositories(getenv("PIPE_PULSE_REPOSITORIES"))
	if len(configuration.Repositories) == 0 {
		return Config{}, errors.New("personal profile requires PIPE_PULSE_REPOSITORIES")
	}
	if container {
		return Config{}, errors.New("personal container mode is unavailable until persistent storage and background refresh are implemented")
	}
	for _, repository := range configuration.Repositories {
		if err := validateRepository(repository); err != nil {
			return Config{}, err
		}
	}
	if err := validateAddress(address, container, true); err != nil {
		return Config{}, err
	}

	configuration.GitHubToken, err = loadToken(getenv)
	if err != nil {
		return Config{}, err
	}
	configuration.RefreshInterval, err = parseDurationSetting("PIPE_PULSE_REFRESH_INTERVAL", getenv("PIPE_PULSE_REFRESH_INTERVAL"), defaultRefreshInterval)
	if err != nil {
		return Config{}, err
	}
	configuration.RefreshJitter, err = parseDurationSetting("PIPE_PULSE_REFRESH_JITTER", getenv("PIPE_PULSE_REFRESH_JITTER"), defaultRefreshJitter)
	if err != nil {
		return Config{}, err
	}
	configuration.StaleAfter, err = parseDurationSetting("PIPE_PULSE_STALE_AFTER", getenv("PIPE_PULSE_STALE_AFTER"), defaultStaleAfter)
	if err != nil {
		return Config{}, err
	}
	configuration.RetentionDays, err = parseRetentionDays(getenv("PIPE_PULSE_RETENTION_DAYS"))
	if err != nil {
		return Config{}, err
	}
	databasePath := strings.TrimSpace(getenv("PIPE_PULSE_DB_PATH"))
	if databasePath == "" {
		return Config{}, errors.New("personal profile requires PIPE_PULSE_DB_PATH")
	}
	configuration.DatabasePath = filepath.Clean(databasePath)
	if err := validatePersonalRuntimeSettings(configuration); err != nil {
		return Config{}, err
	}
	return configuration, nil
}

func parseProfile(value string) (Profile, error) {
	switch Profile(strings.ToLower(strings.TrimSpace(value))) {
	case "", ProfileDemo:
		return ProfileDemo, nil
	case ProfilePersonal:
		return ProfilePersonal, nil
	default:
		return "", errors.New("PIPE_PULSE_PROFILE must be demo or personal")
	}
}

func parseContainer(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, errors.New("PIPE_PULSE_CONTAINER must be true or false")
	}
}

func validateDemoSettings(getenv func(string) string) error {
	personalOnly := []string{
		"GITHUB_TOKEN",
		"GITHUB_TOKEN_FILE",
		"PIPE_PULSE_REPOSITORIES",
		"PIPE_PULSE_GITHUB_API_URL",
		"PIPE_PULSE_GITHUB_API_VERSION",
		"PIPE_PULSE_GITHUB_WEB_URL",
		"PIPE_PULSE_DB_PATH",
		"PIPE_PULSE_REFRESH_INTERVAL",
		"PIPE_PULSE_REFRESH_JITTER",
		"PIPE_PULSE_STALE_AFTER",
		"PIPE_PULSE_RETENTION_DAYS",
	}
	for _, name := range personalOnly {
		if strings.TrimSpace(getenv(name)) != "" {
			return fmt.Errorf("demo profile cannot use %s", name)
		}
	}
	return nil
}

func loadToken(getenv func(string) string) (string, error) {
	token := strings.TrimSpace(getenv("GITHUB_TOKEN"))
	path := strings.TrimSpace(getenv("GITHUB_TOKEN_FILE"))
	if (token == "") == (path == "") {
		return "", errors.New("personal profile requires exactly one of GITHUB_TOKEN or GITHUB_TOKEN_FILE")
	}
	if path != "" {
		var err error
		token, err = readTokenFile(path)
		if err != nil {
			return "", err
		}
	}
	if strings.IndexFunc(token, unicode.IsSpace) >= 0 {
		return "", errors.New("GitHub token must not contain whitespace")
	}
	return token, nil
}

func readTokenFile(path string) (string, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return "", errors.New("GITHUB_TOKEN_FILE is not readable")
	}
	if err := validateTokenFileInfo(before); err != nil {
		return "", err
	}

	file, err := os.Open(path)
	if err != nil {
		return "", errors.New("GITHUB_TOKEN_FILE is not readable")
	}
	defer file.Close()
	after, err := file.Stat()
	if err != nil || !os.SameFile(before, after) {
		return "", errors.New("GITHUB_TOKEN_FILE changed while being opened")
	}
	if err := validateTokenFileInfo(after); err != nil {
		return "", err
	}
	contents, err := io.ReadAll(io.LimitReader(file, maxTokenBytes+1))
	if err != nil {
		return "", errors.New("GITHUB_TOKEN_FILE could not be read")
	}
	if len(contents) > maxTokenBytes {
		return "", errors.New("GITHUB_TOKEN_FILE is too large")
	}
	final, err := file.Stat()
	if err != nil || !os.SameFile(before, final) {
		return "", errors.New("GITHUB_TOKEN_FILE changed while being read")
	}
	if err := validateTokenFileInfo(final); err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(contents))
	if token == "" {
		return "", errors.New("GITHUB_TOKEN_FILE is empty")
	}
	return token, nil
}

func validateTokenFileInfo(info os.FileInfo) error {
	if !info.Mode().IsRegular() {
		return errors.New("GITHUB_TOKEN_FILE must be a regular file, not a symlink or device")
	}
	permissions := info.Mode().Perm()
	if permissions&0o400 == 0 || permissions & ^os.FileMode(0o600) != 0 {
		return errors.New("GITHUB_TOKEN_FILE permissions must be 0600 or stricter")
	}
	return nil
}

func validateAddress(address string, container, requireLoopback bool) error {
	if container {
		if address != containerAddress {
			return errors.New("container mode requires PIPE_PULSE_ADDR=:8080")
		}
		return nil
	}
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" {
		return errors.New("PIPE_PULSE_ADDR must contain an explicit host and numeric port")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("PIPE_PULSE_ADDR port must be between 1 and 65535")
	}
	if !requireLoopback {
		return nil
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("personal profile may listen only on localhost or a loopback IP")
	}
	return nil
}

func validatePersonalRuntimeSettings(configuration Config) error {
	if configuration.RefreshInterval < time.Minute || configuration.RefreshInterval > 24*time.Hour {
		return errors.New("PIPE_PULSE_REFRESH_INTERVAL must be between 1m and 24h")
	}
	if configuration.RefreshJitter < 0 || configuration.RefreshJitter > configuration.RefreshInterval/2 {
		return errors.New("PIPE_PULSE_REFRESH_JITTER must be non-negative and no more than half the refresh interval")
	}
	if configuration.StaleAfter <= configuration.RefreshInterval+configuration.RefreshJitter || configuration.StaleAfter > 30*24*time.Hour {
		return errors.New("PIPE_PULSE_STALE_AFTER must exceed refresh interval plus jitter and be no more than 720h")
	}
	if configuration.DatabasePath == "." || configuration.DatabasePath == string(filepath.Separator) || strings.EqualFold(configuration.DatabasePath, ":memory:") {
		return errors.New("PIPE_PULSE_DB_PATH must name a persistent database file")
	}
	if info, err := os.Lstat(configuration.DatabasePath); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("PIPE_PULSE_DB_PATH must be a regular file when it already exists")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return errors.New("PIPE_PULSE_DB_PATH cannot be inspected")
	}
	if time.Duration(configuration.RetentionDays)*24*time.Hour <= configuration.StaleAfter {
		return errors.New("PIPE_PULSE_RETENTION_DAYS must retain data longer than PIPE_PULSE_STALE_AFTER")
	}
	return nil
}

func parseDurationSetting(name, value string, fallback time.Duration) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 5m or 1h", name)
	}
	return parsed, nil
}

func parseRetentionDays(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return defaultRetentionDays, nil
	}
	days, err := strconv.Atoi(value)
	if err != nil || days < 1 || days > 3650 {
		return 0, errors.New("PIPE_PULSE_RETENTION_DAYS must be an integer between 1 and 3650")
	}
	return days, nil
}

func validateRepository(repository string) error {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." || strings.IndexFunc(repository, unicode.IsSpace) >= 0 {
		return errors.New("PIPE_PULSE_REPOSITORIES entries must have owner/repository form")
	}
	return nil
}

func valueOrDefault(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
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
