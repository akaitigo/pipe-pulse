"use strict";

const assert = require("node:assert/strict");
const {
  compareRepositories,
  eligibleP95Median,
  filterAndSortRepositories,
  formatDate,
  formatInteger,
  groupRunsByRetry,
  healthState,
  localizeClientError,
  localizeCollectionWarning,
  mergeRepositoryEvidence,
  messages,
  normalizeCollection,
  normalizeSearchQuery,
  normalizeSearchText,
  overallHeadline,
  overallSummary,
  repositoryLatestEvidence,
  repositoryScoreBreakdown,
  runConclusion,
  runTimingSeconds,
  runTimestampMilliseconds,
  readViewState,
  relativeAge,
  repositoryAttention,
  safeRunURL,
  timingMetric,
  t,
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
  query: "acme/widgets",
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
assert.equal(normalizeSearchText(" \nＡＣＭＥ／Ｗｉｄｇｅｔｓ\n "), "acme/widgets");
assert.equal(normalizeSearchQuery("　採用／ポートフォリオ　"), "採用/ポートフォリオ");
assert.equal(Array.from(normalizeSearchQuery("全".repeat(121))).length, 120, "query limit is 120 Unicode code points");
assert.equal(Array.from(normalizeSearchQuery("😀".repeat(121))).length, 120, "query limit must not split surrogate pairs");
assert.equal(
  viewStateSearch({ filter: "all", query: " ＡＣＭＥ／採用 ダッシュボード ", windowDays: "90", unknown: "exposed" }),
  "q=acme%2F%E6%8E%A1%E7%94%A8+%E3%83%80%E3%83%83%E3%82%B7%E3%83%A5%E3%83%9C%E3%83%BC%E3%83%89&window=90"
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
assert.deepEqual(
  filterAndSortRepositories([{ full_name: "ＡＣＭＥ／採用ポートフォリオ", score: 80, total_runs: 1 }], "all", " acme/採用 ")
    .map(function (repository) { return repository.full_name; }),
  ["ＡＣＭＥ／採用ポートフォリオ"],
  "repository search must normalize full-width path characters"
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

assert.deepEqual(repositoryLatestEvidence({ latest_completed_at: "2026-08-24T10:00:00Z", _collection: { latest_completed_at: "2026-08-24T10:01:00Z" } }), {
  label: "最新の集計対象run",
  value: "2026-08-24T10:00:00Z"
});
assert.deepEqual(repositoryLatestEvidence({ _collection: { latest_completed_at: "2026-08-24T10:01:00Z" } }), {
  label: "最新の完了run",
  value: "2026-08-24T10:01:00Z"
});
assert.equal(repositoryScoreBreakdown({ collection_status: "failed", score_breakdown: { success_points: 0 } }), null);
assert.equal(repositoryScoreBreakdown({ _evidencePlaceholder: true, score_breakdown: { success_points: 0 } }), null);
assert.deepEqual(repositoryScoreBreakdown({ collection_status: "complete", score_breakdown: { success_points: 42 } }), { success_points: 42 });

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
assert.equal(relativeAge("2026-08-24T10:01:00Z", "2026-08-24T10:00:00Z"), "たった今、収集しました");
assert.equal(relativeAge("2026-08-24T09:30:00Z", "2026-08-24T10:00:00Z"), "30分前に収集");
assert.equal(relativeAge("2026-08-24T09:30:00", "2026-08-24T10:00:00Z"), "収集時刻を確認できません");

const retryGroups = groupRunsByRetry([
  { run_id: "90071992547409931234", attempt: 2, conclusion: "success" },
  { run_id: "90071992547409931234", attempt: 1, conclusion: "failure" },
  { run_id: "43", attempt: 1, conclusion: "success" }
]);
assert.equal(retryGroups.length, 2);
assert.deepEqual(retryGroups[0].runs.map(function (run) { return run.attempt; }), [1, 2]);
assert.equal(groupRunsByRetry(manyRuns).reduce(function (count, group) { return count + group.runs.length; }, 0), 20);

assert.deepEqual(healthState(0, 0), { key: "neutral", label: "データなし" });
assert.deepEqual(healthState(0, 1), { key: "critical", label: "対応が必要" });
assert.deepEqual(healthState(91, 10), { key: "stable", label: "良好" });
assert.equal(overallHeadline(0), "最初の workflow run を待っています。");
assert.equal(overallHeadline(1), "デリバリーの状態を確認できます。");

const emptySummary = overallSummary(0, 3, "neutral");
assert.match(emptySummary, /対象となる workflow run/);
assert.doesNotMatch(emptySummary, /失敗がデリバリーを妨げています/);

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
assert.equal(runTimingSeconds({ started_at: "2026-08-24T09:59:00Z", completed_at: "2026-08-24T10:00:00Z", duration_seconds: 60 }, "started_at", "completed_at", "duration_seconds"), 60);
assert.equal(runTimingSeconds({ started_at: null, completed_at: "2026-08-24T10:00:00Z", duration_seconds: 0 }, "started_at", "completed_at", "duration_seconds"), null);
assert.equal(runTimingSeconds({ created_at: "2026-08-24T09:58:00Z", started_at: null, queue_seconds: 0 }, "created_at", "started_at", "queue_seconds"), null);

const jstDate = formatDate("2026-08-24T10:00:00Z");
assert.match(jstDate, /^2026\/08\/24\(.+\) 19:00:00（JST・日本標準時）$/, "UTC timestamps must be rendered in an explicit JST display");
assert.equal(formatDate("2026-08-24T19:00:00+09:00"), jstDate, "equivalent offsets must render identically");
assert.equal(formatDate("2026-08-24T19:00:00"), "時刻不明", "timezone-less timestamps must never be rendered ambiguously");
assert.equal(formatDate("not-a-date"), "時刻不明");
assert.equal(formatInteger(12345), "12,345", "numbers use ja-JP formatting");

assert.equal(localizeClientError(new TypeError("Failed to fetch")), "API から利用可能な応答を受け取れませんでした。");
assert.equal(localizeClientError(new Error("スナップショットを取得できません。")), "スナップショットを取得できません。");
assert.equal(
  localizeCollectionWarning("owner/repo: rate limited"),
  "owner/repo: GitHub APIのレート制限に達したため、収集を完了できませんでした。"
);
assert.equal(
  localizeCollectionWarning("owner/repo: attempt request limit reached"),
  "owner/repo: attempt の追加取得上限に達したため、一部の証拠のみ表示しています。"
);
assert.equal(
  localizeCollectionWarning("owner/repo: collection reached the 300-run repository limit"),
  "owner/repo: 収集上限の300件に達したため、一部の証拠のみ表示しています。"
);
assert.equal(
  localizeCollectionWarning("owner/repo: opaque backend failure"),
  "owner/repo: 収集中にエラーが発生しました。詳細はサーバーログを確認してください。",
  "unknown backend English must not leak into user-facing copy"
);

const technicalOnlyMessages = new Set([
  "attempt",
  "factRunID",
  "factWorkflowID",
  "flakyRecovery",
  "percentilesShort",
  "runGroup",
  "workflowFallback"
]);
Object.entries(messages).forEach(function ([key, value]) {
  assert.equal(typeof value, "string", "message catalog values must be strings: " + key);
  assert.ok(value.length > 0, "message catalog values must not be empty: " + key);
  if (!technicalOnlyMessages.has(key)) {
    assert.match(value, /[ぁ-んァ-ヶ一-龠]/u, "non-technical user-facing message must contain natural Japanese: " + key);
  }
});
assert.equal(t("missing.translation.key"), "表示文言を取得できません。", "missing translation keys must never be exposed");
assert.equal(t("repositoryCount", { count: 12 }), "12 リポジトリ");
