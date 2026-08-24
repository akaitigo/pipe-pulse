"use strict";

const assert = require("node:assert/strict");
const {
  eligibleP95Median,
  healthState,
  overallHeadline,
  overallSummary,
  runConclusion,
  runTimestampMilliseconds,
  safeRunURL,
  timingMetric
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
