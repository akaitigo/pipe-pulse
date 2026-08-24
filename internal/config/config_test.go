package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLoadDemoDefaults(t *testing.T) {
	t.Parallel()

	got, err := Load(func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Profile != ProfileDemo || got.Address != defaultAddress || got.Container || got.GitHubToken != "" || got.DatabasePath != "" {
		t.Fatalf("demo defaults = %#v", got)
	}
	if got.GitHubAPIURL != defaultAPIURL || got.GitHubWebURL != "" || got.GitHubAPIVersion != defaultAPIVersion {
		t.Fatalf("GitHub defaults = %#v", got)
	}
	if got.RefreshInterval != defaultRefreshInterval || got.RefreshJitter != defaultRefreshJitter || got.StaleAfter != defaultStaleAfter || got.RetentionDays != defaultRetentionDays {
		t.Fatalf("runtime defaults = %#v", got)
	}
	if !reflect.DeepEqual(got.Repositories, defaultRepositories) {
		t.Fatalf("repositories = %v, want %v", got.Repositories, defaultRepositories)
	}
	got.Repositories[0] = "mutated"
	if defaultRepositories[0] == "mutated" {
		t.Fatal("Load returned the package default backing array")
	}
}

func TestLoadDemoContainerDefaultsToInternalAddress(t *testing.T) {
	t.Parallel()

	got, err := Load(mapEnvironment(map[string]string{
		"PIPE_PULSE_PROFILE":   " demo ",
		"PIPE_PULSE_CONTAINER": "true",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Address != containerAddress || !got.Container {
		t.Fatalf("container defaults = %#v", got)
	}
}

func TestLoadRejectsUnknownProfileAndContainerValue(t *testing.T) {
	t.Parallel()

	tests := []map[string]string{
		{"PIPE_PULSE_PROFILE": "production"},
		{"PIPE_PULSE_CONTAINER": "yes"},
	}
	for _, values := range tests {
		if _, err := Load(mapEnvironment(values)); err == nil {
			t.Fatalf("Load(%v) error = nil", values)
		}
	}
	if _, err := Load(nil); err == nil {
		t.Fatal("Load(nil) error = nil")
	}
}

func TestLoadDemoRejectsPersonalOnlySettings(t *testing.T) {
	t.Parallel()

	settings := map[string]string{
		"GITHUB_TOKEN":                  "secret",
		"GITHUB_TOKEN_FILE":             "/tmp/token",
		"PIPE_PULSE_REPOSITORIES":       "owner/repo",
		"PIPE_PULSE_GITHUB_API_URL":     "https://poison.invalid",
		"PIPE_PULSE_GITHUB_API_VERSION": "2022-11-28",
		"PIPE_PULSE_GITHUB_WEB_URL":     "https://github.example",
		"PIPE_PULSE_DB_PATH":            "data/pipe-pulse.db",
		"PIPE_PULSE_REFRESH_INTERVAL":   "10m",
		"PIPE_PULSE_REFRESH_JITTER":     "1m",
		"PIPE_PULSE_STALE_AFTER":        "30m",
		"PIPE_PULSE_RETENTION_DAYS":     "30",
	}
	for name, value := range settings {
		name, value := name, value
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := Load(mapEnvironment(map[string]string{name: value}))
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("Load() error = %v, want conflict naming %s", err, name)
			}
		})
	}
}

func TestLoadPersonalFromEnvironment(t *testing.T) {
	t.Parallel()

	databasePath := filepath.Join(t.TempDir(), "pulse.db")
	got, err := Load(mapEnvironment(map[string]string{
		"PIPE_PULSE_PROFILE":            " PERSONAL ",
		"PIPE_PULSE_ADDR":               " localhost:9090 ",
		"PIPE_PULSE_REPOSITORIES":       " owner/one,owner/two, owner/one ,,",
		"GITHUB_TOKEN":                  " token-value ",
		"PIPE_PULSE_GITHUB_API_URL":     " https://ghe.example/api/v3 ",
		"PIPE_PULSE_GITHUB_WEB_URL":     " https://ghe.example/ ",
		"PIPE_PULSE_GITHUB_API_VERSION": " 2022-11-28 ",
		"PIPE_PULSE_DB_PATH":            " " + databasePath + " ",
		"PIPE_PULSE_REFRESH_INTERVAL":   "10m",
		"PIPE_PULSE_REFRESH_JITTER":     "1m",
		"PIPE_PULSE_STALE_AFTER":        "30m",
		"PIPE_PULSE_RETENTION_DAYS":     "365",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Profile != ProfilePersonal || got.Address != "localhost:9090" || got.Container {
		t.Fatalf("profile/address = %#v", got)
	}
	if !reflect.DeepEqual(got.Repositories, []string{"owner/one", "owner/two"}) {
		t.Fatalf("repositories = %v", got.Repositories)
	}
	if got.GitHubToken != "token-value" || got.DatabasePath != databasePath {
		t.Fatal("token or database path was not normalized")
	}
	if got.GitHubAPIURL != "https://ghe.example/api/v3" || got.GitHubWebURL != "https://ghe.example/" || got.GitHubAPIVersion != "2022-11-28" {
		t.Fatalf("GitHub overrides = %#v", got)
	}
	if got.RefreshInterval != 10*time.Minute || got.RefreshJitter != time.Minute || got.StaleAfter != 30*time.Minute || got.RetentionDays != 365 {
		t.Fatalf("runtime overrides = %#v", got)
	}
}

func TestLoadPersonalRequiresExplicitRepositories(t *testing.T) {
	t.Parallel()

	tests := []string{"", "  , ", "owner", "owner/repo/extra", "../repo", "owner/with space"}
	for _, repositories := range tests {
		repositories := repositories
		t.Run(repositories, func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			values["PIPE_PULSE_REPOSITORIES"] = repositories
			if _, err := Load(mapEnvironment(values)); err == nil {
				t.Fatalf("Load() accepted repositories %q", repositories)
			}
		})
	}
}

func TestLoadPersonalRequiresExactlyOneTokenSource(t *testing.T) {
	t.Parallel()

	path := writeTokenFile(t, "same-token\n", 0o600)
	tests := []struct {
		name  string
		token string
		file  string
	}{
		{name: "neither"},
		{name: "both even when values match", token: "same-token", file: path},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			values["GITHUB_TOKEN"] = test.token
			values["GITHUB_TOKEN_FILE"] = test.file
			if _, err := Load(mapEnvironment(values)); err == nil || !strings.Contains(err.Error(), "exactly one") {
				t.Fatalf("Load() error = %v", err)
			}
		})
	}
}

func TestLoadPersonalReadsOwnerOnlyTokenFile(t *testing.T) {
	t.Parallel()

	for _, mode := range []os.FileMode{0o600, 0o400} {
		mode := mode
		t.Run(mode.String(), func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			values["GITHUB_TOKEN"] = ""
			values["GITHUB_TOKEN_FILE"] = writeTokenFile(t, " file-token\n", mode)
			got, err := Load(mapEnvironment(values))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if got.GitHubToken != "file-token" {
				t.Fatalf("GitHubToken = %q", got.GitHubToken)
			}
		})
	}
}

func TestLoadPersonalRejectsUnsafeTokenFilesWithoutLeakingContents(t *testing.T) {
	t.Parallel()

	secret := "must-never-appear"
	directory := t.TempDir()
	regular := writeTokenFile(t, secret, 0o600)
	symlink := filepath.Join(t.TempDir(), "token-link")
	if err := os.Symlink(regular, symlink); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		path string
	}{
		{name: "directory", path: directory},
		{name: "symlink", path: symlink},
		{name: "world-readable", path: writeTokenFile(t, secret, 0o644)},
		{name: "owner-executable", path: writeTokenFile(t, secret, 0o700)},
		{name: "empty", path: writeTokenFile(t, " \n", 0o600)},
		{name: "oversized", path: writeTokenFile(t, strings.Repeat("x", maxTokenBytes+1), 0o600)},
		{name: "embedded-whitespace", path: writeTokenFile(t, secret+"\nsecond", 0o600)},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			values["GITHUB_TOKEN"] = ""
			values["GITHUB_TOKEN_FILE"] = test.path
			_, err := Load(mapEnvironment(values))
			if err == nil {
				t.Fatal("Load() error = nil")
			}
			if strings.Contains(err.Error(), secret) {
				t.Fatalf("error leaked token contents: %v", err)
			}
		})
	}
}

func TestLoadPersonalRejectsWhitespaceInEnvironmentToken(t *testing.T) {
	t.Parallel()

	values := personalEnvironment(t)
	values["GITHUB_TOKEN"] = "must-never appear"
	_, err := Load(mapEnvironment(values))
	if err == nil || strings.Contains(err.Error(), "must-never") {
		t.Fatalf("unsafe error = %v", err)
	}
}

func TestLoadPersonalBindValidation(t *testing.T) {
	t.Parallel()

	validNative := []string{"127.0.0.1:8080", "localhost:9000", "[::1]:8080"}
	for _, address := range validNative {
		values := personalEnvironment(t)
		values["PIPE_PULSE_ADDR"] = address
		if _, err := Load(mapEnvironment(values)); err != nil {
			t.Errorf("Load() rejected native address %q: %v", address, err)
		}
	}

	invalidNative := []string{"", ":8080", "0.0.0.0:8080", "192.0.2.1:8080", "localhost:0", "localhost:http"}
	for _, address := range invalidNative {
		values := personalEnvironment(t)
		values["PIPE_PULSE_ADDR"] = address
		if address == "" {
			// An omitted native address has the safe loopback default.
			continue
		}
		if _, err := Load(mapEnvironment(values)); err == nil {
			t.Errorf("Load() accepted native address %q", address)
		}
	}

	container := personalEnvironment(t)
	container["PIPE_PULSE_CONTAINER"] = "true"
	container["PIPE_PULSE_ADDR"] = ""
	if _, err := Load(mapEnvironment(container)); err == nil || !strings.Contains(err.Error(), "personal container mode") {
		t.Fatalf("personal container Load() error = %v", err)
	}
}

func TestLoadPersonalRuntimeSettingBoundaries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		override map[string]string
		wantErr  bool
	}{
		{name: "minimum valid", override: map[string]string{"PIPE_PULSE_REFRESH_INTERVAL": "1m", "PIPE_PULSE_REFRESH_JITTER": "30s", "PIPE_PULSE_STALE_AFTER": "2m", "PIPE_PULSE_RETENTION_DAYS": "1"}},
		{name: "maximum interval valid", override: map[string]string{"PIPE_PULSE_REFRESH_INTERVAL": "24h", "PIPE_PULSE_REFRESH_JITTER": "12h", "PIPE_PULSE_STALE_AFTER": "37h"}},
		{name: "interval too short", override: map[string]string{"PIPE_PULSE_REFRESH_INTERVAL": "59s"}, wantErr: true},
		{name: "interval too long", override: map[string]string{"PIPE_PULSE_REFRESH_INTERVAL": "24h1s", "PIPE_PULSE_STALE_AFTER": "48h"}, wantErr: true},
		{name: "malformed interval", override: map[string]string{"PIPE_PULSE_REFRESH_INTERVAL": "often"}, wantErr: true},
		{name: "negative jitter", override: map[string]string{"PIPE_PULSE_REFRESH_JITTER": "-1s"}, wantErr: true},
		{name: "jitter over half", override: map[string]string{"PIPE_PULSE_REFRESH_JITTER": "2m31s"}, wantErr: true},
		{name: "stale equals maximum delay", override: map[string]string{"PIPE_PULSE_STALE_AFTER": "5m30s"}, wantErr: true},
		{name: "stale too long", override: map[string]string{"PIPE_PULSE_STALE_AFTER": "721h", "PIPE_PULSE_RETENTION_DAYS": "100"}, wantErr: true},
		{name: "retention too short", override: map[string]string{"PIPE_PULSE_STALE_AFTER": "25h", "PIPE_PULSE_RETENTION_DAYS": "1"}, wantErr: true},
		{name: "retention malformed", override: map[string]string{"PIPE_PULSE_RETENTION_DAYS": "90d"}, wantErr: true},
		{name: "retention too long", override: map[string]string{"PIPE_PULSE_RETENTION_DAYS": "3651"}, wantErr: true},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			for name, value := range test.override {
				values[name] = value
			}
			_, err := Load(mapEnvironment(values))
			if test.wantErr && err == nil {
				t.Fatal("Load() error = nil")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("Load() error = %v", err)
			}
		})
	}
}

func TestLoadPersonalDatabasePathValidation(t *testing.T) {
	t.Parallel()

	existingFile := filepath.Join(t.TempDir(), "existing.db")
	if err := os.WriteFile(existingFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "missing", wantErr: true},
		{name: "current directory", path: ".", wantErr: true},
		{name: "root", path: string(filepath.Separator), wantErr: true},
		{name: "memory database", path: ":memory:", wantErr: true},
		{name: "existing directory", path: t.TempDir(), wantErr: true},
		{name: "existing file", path: existingFile},
		{name: "new file", path: filepath.Join(t.TempDir(), "new.db")},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			values := personalEnvironment(t)
			values["PIPE_PULSE_DB_PATH"] = test.path
			_, err := Load(mapEnvironment(values))
			if (err != nil) != test.wantErr {
				t.Fatalf("Load() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func personalEnvironment(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"PIPE_PULSE_PROFILE":      "personal",
		"PIPE_PULSE_REPOSITORIES": "owner/repository",
		"GITHUB_TOKEN":            "test-token",
		"PIPE_PULSE_DB_PATH":      filepath.Join(t.TempDir(), "pipe-pulse.db"),
	}
}

func mapEnvironment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func writeTokenFile(t *testing.T, contents string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAllowsDatabasePathWithMissingParent(t *testing.T) {
	t.Parallel()

	values := personalEnvironment(t)
	values["PIPE_PULSE_DB_PATH"] = filepath.Join(t.TempDir(), "missing-parent", "pulse.db")
	_, err := Load(mapEnvironment(values))
	if err != nil {
		// A missing parent is valid at configuration time; the future store owns
		// directory creation and its errors.
		t.Fatalf("Load() error = %v", err)
	}
}
