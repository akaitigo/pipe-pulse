"use strict";

const assert = require("node:assert/strict");
const {
  compareRepositories,
  eligibleP95Median,
  filterAndSortRepositories,
  groupRunsByRetry,
  healthState,
  mergeRepositoryEvidence,
  normalizeCollection,
  overallHeadline,
  overallSummary,
  runConclusion,
  runTimestampMilliseconds,
  readViewState,
  relativeAge,
  repositoryAttention,
  safeRunURL,
  timingMetric,
  viewStateSearch,
  workflowRunLink
} = require("../static/app.js");

const accepted = [
  {
    url: "https://github.com/akaitigo/open-pos/actions/runs/278223085208",
    origin: "https://github.com"
  },
  {
    url: "https://github.com/akaitigo/open-pos/actions/runs/278223085208/attempts/2",
    origin: "https://github.com/"
  },
  {
    url: "https://github.example.test/platform/ci-tools/actions/runs/42",
    origin: "https://github.example.test"
  },
  {
    url: "https://ghe.example.test:8443/acme/.github/actions/runs/9001/",
    origin: "https://ghe.example.test:8443"
  }
];

accepted.forEach(function (testCase) {
  assert.equal(
    safeRunURL(testCase.url, testCase.origin),
    testCase.url,
    "expected Actions run URL to be accepted: " + testCase.url
  );
});

const rejected = [
  { url: "https://evil.test/akaitigo/open-pos/actions/runs/1", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://evil.test" },
  { url: "https://evil.test/phish", origin: "https://evil.test" },
  { url: "https://attacker:secret@github.com/akaitigo/open-pos/actions/runs/1", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1?redirect=https://evil.test", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1#https://evil.test", origin: "https://github.com" },
  { url: "http://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://github.com" },
  { url: "javascript:alert(1)", origin: "https://github.com" },
  { url: "/akaitigo/open-pos/actions/runs/1", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/issues/1", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/not-a-number", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1/attempts/0", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1/attempts/latest", origin: "https://github.com" },
  { url: "https://github.com/akaitigo%2Fevil/open-pos/actions/runs/1", origin: "https://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "http://github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://user:secret@github.com" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://github.com/settings" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://github.com?next=https://evil.test" },
  { url: "https://github.com/akaitigo/open-pos/actions/runs/1", origin: "https://github.com#evil" }
];

rejected.forEach(function (testCase) {
  assert.equal(
    safeRunURL(testCase.url, testCase.origin),
    null,
    "expected unsafe URL/origin pair to be rejected: " + testCase.url + " against " + testCase.origin
  );
});

assert.equal(
  workflowRunLink("https://github.com/acme/widgets/actions/runs/42", "https://github.com", "fixture"),
  null,
  "fixture evidence must never produce an external run link"
);
assert.equal(
  workflowRunLink("https://github.com/acme/widgets/actions/runs/42", "https://github.com", "github"),
  "https://github.com/acme/widgets/actions/runs/42"
);

assert.deepEqual(readViewState("?filter=flaky&q=Acme%2FWidgets&window=30"), {
  filter: "flaky",
  query: "Acme/Widgets",
  windowDays: "30"
});
assert.deepEqual(readViewState("?filter=unsupported&window=365"), {
  filter: "all",
  query: "",
  windowDays: "90"
});
assert.equal(
  viewStateSearch({ filter: "failures", query: "acme/widgets", windowDays: "7" }),
  "filter=failures&q=acme%2Fwidgets&window=7"
);

const repositories = [
  { full_name: "acme/healthy", score: 95, total_runs: 10 },
  { full_name: "acme/low", score: 40, total_runs: 10 },
  { full_name: "acme/flaky", score: 80, total_runs: 10, flaky_recoveries: 1 },
  { full_name: "acme/failed-run", score: 90, total_runs: 10, failed_runs: 1 },
  { full_name: "acme/open", score: 99, total_runs: 10, open_failure_episodes: 1 },
  { full_name: "acme/collection-failed", score: 0, total_runs: 0, collection_status: "failed" },
  { full_name: "acme/partial", score: 90, total_runs: 10, collection_status: "partial" },
  { full_name: "acme/slow", score: 88, total_runs: 10, p95_duration_seconds: 601 },
  { full_name: "acme/no-data", score: 0, total_runs: 0 }
];

assert.deepEqual(
  filterAndSortRepositories(repositories, "all", "").map(function (repository) { return repository.full_name; }),
  [
    "acme/collection-failed",
    "acme/open",
    "acme/failed-run",
    "acme/flaky",
    "acme/low",
    "acme/slow",
    "acme/partial",
    "acme/healthy",
    "acme/no-data"
  ],
  "repositories must be stably ranked by failure evidence before score and name"
);
assert.deepEqual(
  filterAndSortRepositories(repositories, "failures", "").map(function (repository) { return repository.full_name; }),
  ["acme/open", "acme/failed-run"]
);
assert.deepEqual(
  filterAndSortRepositories(repositories, "flaky", "").map(function (repository) { return repository.full_name; }),
  ["acme/flaky"]
);
assert.deepEqual(
  filterAndSortRepositories(repositories, "slow", "").map(function (repository) { return repository.full_name; }),
  ["acme/slow"]
);
assert.deepEqual(
  filterAndSortRepositories(repositories, "no-data", "").map(function (repository) { return repository.full_name; }),
  ["acme/no-data"]
);
assert.deepEqual(
  filterAndSortRepositories(repositories, "all", "FAILED-RUN").map(function (repository) { return repository.full_name; }),
  ["acme/failed-run"],
  "repository search must be case-insensitive"
);
assert.equal(repositoryAttention(repositories[6]).needsAttention, true, "partial collection needs attention");
assert.equal(repositoryAttention({ total_runs: 0, p95_duration_seconds: 999 }).slow, false, "no-data repositories are not slow");
assert.equal(compareRepositories(
  { full_name: "acme/b", total_runs: 5, score: 80 },
  { full_name: "acme/a", total_runs: 5, score: 80 }
), 1, "repository name is the stable final sort key");

const manyRuns = Array.from({ length: 25 }, function (_, index) {
  return { run_id: String(index + 1), conclusion: "success" };
});
const merged = mergeRepositoryEvidence({
  repositories: [{ full_name: "acme/healthy", total_runs: 25, runs: manyRuns }],
  repository_collection: [
    { full_name: "acme/healthy", status: "complete" },
    { full_name: "acme/unavailable", status: "failed", warning: "rate limited" },
    { full_name: "acme/partial-only", status: "partial", eligible_runs: 3 }
  ]
});
assert.equal(merged.length, 3, "collection-only repositories remain visible");
assert.equal(merged[0].runs.length, 20, "repository evidence is bounded to 20 runs");
assert.equal(merged[1]._evidencePlaceholder, true);
assert.equal(merged[1].collection_status, "failed");
assert.equal(merged[2].total_runs, 3);

assert.deepEqual(normalizeCollection({
  generated_at: "2026-08-24T10:00:00Z",
  collection: {
    started_at: "2026-08-24T09:59:00Z",
    completed_at: "2026-08-24T10:00:00Z",
    observation_window_days: 30,
    configured_repositories: 4,
    complete_repositories: 2,
    partial_repositories: 1,
    failed_repositories: 1,
    run_cap_per_repository: 100,
    cache_expires_at: "2026-08-24T10:05:00Z"
  }
}, merged), {
  structured: true,
  startedAt: "2026-08-24T09:59:00Z",
  completedAt: "2026-08-24T10:00:00Z",
  observationFrom: null,
  observationTo: null,
  observationWindowDays: 30,
  configured: 4,
  complete: 2,
  partial: 1,
  failed: 1,
  maxRuns: 100,
  cacheExpiresAt: "2026-08-24T10:05:00Z"
});
assert.equal(relativeAge("2026-08-24T10:01:00Z", "2026-08-24T10:00:00Z"), "Collected just now");
assert.equal(relativeAge("2026-08-24T09:30:00Z", "2026-08-24T10:00:00Z"), "Collected 30m ago");

const retryGroups = groupRunsByRetry([
  { run_id: "90071992547409931234", attempt: 2, conclusion: "success" },
  { run_id: "90071992547409931234", attempt: 1, conclusion: "failure" },
  { run_id: "43", attempt: 1, conclusion: "success" }
]);
assert.equal(retryGroups.length, 2);
assert.deepEqual(retryGroups[0].runs.map(function (run) { return run.attempt; }), [1, 2]);
assert.equal(groupRunsByRetry(manyRuns).reduce(function (count, group) { return count + group.runs.length; }, 0), 20);

assert.deepEqual(healthState(0, 0), { key: "neutral", label: "No data" });
assert.deepEqual(healthState(0, 1), { key: "critical", label: "Needs attention" });
assert.deepEqual(healthState(91, 10), { key: "stable", label: "Strong" });
assert.equal(overallHeadline(0), "Waiting for the first workflow pulse.");
assert.equal(overallHeadline(1), "Your delivery system has a pulse.");

const emptySummary = overallSummary(0, 3, "neutral");
assert.match(emptySummary, /No eligible workflow runs/);
assert.doesNotMatch(emptySummary, /failures|disrupt/i);

assert.equal(eligibleP95Median([
  { total_runs: 0, p95_duration_seconds: 0 },
  { total_runs: 8, p95_duration_seconds: 0, _evidencePlaceholder: true },
  { total_runs: 7, p95_duration_seconds: 200 },
  { total_runs: 5, p95_duration_seconds: 400 }
]), 300);
assert.equal(eligibleP95Median([{ total_runs: 0, p95_duration_seconds: 0 }]), null);
assert.deepEqual(timingMetric(0, 0, 0), { available: false, p50: null, p95: null });
assert.deepEqual(timingMetric(120, 300, 5), { available: true, p50: 120, p95: 300 });

assert.equal(runConclusion({ conclusion: "SUCCESS", status: "failure" }), "success");
assert.equal(runConclusion({ status: "failure" }), "failure");
assert.equal(runConclusion({}), "unknown");
assert.equal(runTimestampMilliseconds({ completed_at: "2026-08-24T10:00:00Z", started_at: "2020-01-01T00:00:00Z" }), Date.parse("2026-08-24T10:00:00Z"));
assert.equal(runTimestampMilliseconds({ started_at: "2026-08-24T09:59:00Z" }), Date.parse("2026-08-24T09:59:00Z"));
assert.equal(runTimestampMilliseconds({ created_at: "2026-08-24T09:58:00Z" }), Date.parse("2026-08-24T09:58:00Z"));
assert.equal(runTimestampMilliseconds({ completed_at: null, started_at: null, created_at: null }), null);
assert.equal(runTimestampMilliseconds({ completed_at: "invalid" }), null);
