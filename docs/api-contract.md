# Dashboard API contract

## `GET /healthz`

Returns `200 OK` with:

```json
{"status":"ok"}
```

## `GET /api/v1/dashboard?window_days=7|30|90`

Returns the current reliability snapshot. `window_days` is optional and defaults
to `90`:

```json
{
  "generated_at": "2026-08-24T10:00:12Z",
  "source": "github",
  "run_url_origin": "https://github.com",
  "collection": {
    "started_at": "2026-08-24T10:00:00Z",
    "completed_at": "2026-08-24T10:00:12Z",
    "observation_from": "2026-05-26T10:00:00Z",
    "observation_to": "2026-08-24T10:00:00Z",
    "observation_window_days": 90,
    "configured_repositories": 1,
    "complete_repositories": 1,
    "partial_repositories": 0,
    "failed_repositories": 0,
    "max_runs_per_repository": 300,
    "cache_expires_at": "2026-08-24T10:01:12Z"
  },
  "repository_collection": [
    {
      "full_name": "akaitigo/open-pos",
      "status": "complete",
      "listed_runs": 2,
      "eligible_runs": 1,
      "truncated": false,
      "latest_completed_at": "2026-08-24T09:55:00Z",
      "warning": null
    }
  ],
  "overall": {
    "score": 30,
    "total_runs": 1,
    "success_rate": 0,
    "flaky_recoveries": 0,
    "score_breakdown": {
      "success_points": 0,
      "flaky_points": 20,
      "queue_points": 9.833333333333334,
      "negative_runs": 1,
      "eligible_runs": 1
    }
  },
  "repositories": [
    {
      "full_name": "akaitigo/open-pos",
      "score": 30,
      "score_breakdown": {
        "success_points": 0,
        "flaky_points": 20,
        "queue_points": 9.833333333333334,
        "negative_runs": 1,
        "eligible_runs": 1
      },
      "total_runs": 1,
      "successful_runs": 0,
      "failed_runs": 1,
      "success_rate": 0,
      "p50_duration_seconds": 190,
      "p95_duration_seconds": 190,
      "p50_queue_seconds": 10,
      "p95_queue_seconds": 10,
      "flaky_recoveries": 0,
      "mttr_seconds": null,
      "latest_eligible_conclusion": "failure",
      "latest_completed_at": "2026-08-24T09:53:10Z",
      "open_failure_episodes": 1,
      "runs": [
        {
          "run_id": "123456789012345678",
          "workflow_id": "98765432101234567",
          "attempt": 2,
          "workflow_name": "CI",
          "conclusion": "failure",
          "status": "failure",
          "event": "push",
          "head_branch": "main",
          "head_sha": "abc1234",
          "created_at": "2026-08-24T09:49:50Z",
          "started_at": "2026-08-24T09:50:00Z",
          "completed_at": "2026-08-24T09:53:10Z",
          "queue_seconds": 10,
          "duration_seconds": 190,
          "is_flaky_recovery": false,
          "url": "https://github.com/akaitigo/open-pos/actions/runs/123456789012345678/attempts/2"
        }
      ]
    }
  ],
  "warnings": []
}
```

### Semantics

- Rates are numbers in the inclusive range `0..1`.
- Scores are integers in the inclusive range `0..100`.
- Durations are non-negative integer seconds.
- `mttr_seconds` is `null` when no observed failure has a later successful run.
- `source` is `github`, `fixture`, or `mixed`.
- `collection.started_at` and `collection.completed_at` delimit the collection
  work. They are not aliases for evidence freshness or last success.
- The logical observation window is the half-open UTC interval
  `[observation_from, observation_to)`. `observation_to` is sampled when the
  collection starts, so a slow collection does not silently stretch the window.
- `observation_window_days` is the selected rolling width (`7`, `30`, or `90`).
  Omitting `window_days` selects `90`. Each width has an independent cache entry,
  and cached responses retain their original collection and observation times.
- Unknown query parameters and empty, repeated, malformed, non-integer, or
  unsupported `window_days` values return `400 Bad Request` before collection.
  The response is a non-reflective JSON object such as
  `{"error":"window_days は 7、30、90 のいずれかを指定してください"}`.
- Repository collection status is `complete`, `partial`, or `failed`. A clean
  response with zero eligible runs is `complete`; an error with accurate
  evidence is `partial`; an error without evidence is `failed`.
- Every configured repository appears once in both `repositories` and
  `repository_collection`, including failed and clean-empty repositories.
  Failed repositories have zero-value metrics and do not add fabricated runs to
  `overall`.
- `listed_runs` counts list-endpoint records before attempt expansion, while
  `eligible_runs` counts normalized completed attempts that qualify for metrics.
- `truncated` is true only when a configured list cap was reached while the
  upstream response indicated that another page remained. It is independent of
  partial attempt expansion, which is reported by status and warning.
- `repository_collection[].latest_completed_at` is the newest normalized
  completed attempt used as collection-coverage evidence. It can therefore
  refer to a neutral or skipped attempt and is `null` when no completed attempt
  was observed. `warning` is `null` for complete collection and a redacted
  message otherwise.
- `cache_expires_at` is based on collection completion. Serving a cached
  snapshot must not advance any collection timestamp.
- `run_url_origin` is the exact HTTPS origin against which the browser validates
  outbound workflow-run links. A link on any other origin is not rendered.
- GitHub snapshots provide run URLs when the upstream value passes that policy.
  Fixture snapshots use an empty `url` because their run IDs are synthetic.
- A repository failure must not fail the whole response. It is reported in
  `warnings`, while successfully collected repositories remain available.
- When a bounded attempt expansion returns accurate partial evidence, that
  repository remains present and the omitted evidence is called out in
  `warnings`; inaccurate list-only rerun timestamps are never substituted.

### Scores and repository diagnostics

- `score_breakdown` is present under both `overall` and every repository. Its
  `success_points`, `flaky_points`, and `queue_points` are the unrounded point
  contributions; `negative_runs` and `eligible_runs` expose their count inputs.
  `score` is the rounded, clamped sum of the three point fields. All five fields
  and the score are zero when there are no eligible runs.
- `repositories[].latest_eligible_conclusion` and
  `repositories[].latest_completed_at` always describe the same newest eligible
  attempt. The conclusion is `null` when no eligible attempt exists; its
  timestamp is also nullable when that attempt lacks a normalized completion
  time. Unlike the collection field with the same short name, this diagnostic
  excludes neutral, skipped, queued, and in-progress runs.
- `open_failure_episodes` counts failure-episode keys whose observed history
  ends without a later eligible success. It does not invent an MTTR value for
  those episodes.
- The dashboard performs one `metrics.Analyze` calculation for the combined
  snapshot and one for each repository; fields within a scope are not assembled
  from independently recalculated subsets. See [Metric definitions](metrics.md)
  for the exact calculation and grouping rules.

### Run evidence

`repositories[].runs` contains at most 20 eligible completed attempts. It is
newest first by `completed_at` descending (missing timestamps last), numeric
`run_id` descending, then `attempt` descending. Remaining evidence fields
provide a stable final tie-break, so input order cannot change the response.

| Field | Semantics |
| --- | --- |
| `run_id` | GitHub workflow-run ID encoded as a JSON string. |
| `workflow_id` | GitHub workflow-definition ID encoded as a JSON string. |
| `attempt` | One-based run-attempt number. |
| `workflow_name` | Upstream workflow display name. |
| `conclusion` | Canonical eligible result such as `success` or `failure`. |
| `status` | Deprecated compatibility alias; always equals `conclusion`. |
| `event` | Trigger event, for example `push` or `pull_request`. |
| `head_branch` | Upstream head branch. |
| `head_sha` | First seven characters of the commit SHA, or the complete value when shorter. |
| `created_at` | Nullable UTC creation timestamp. |
| `started_at` | Nullable UTC attempt-start timestamp. |
| `completed_at` | Nullable UTC completion timestamp. |
| `queue_seconds` | Non-negative seconds from creation to start. |
| `duration_seconds` | Non-negative seconds from start to completion. |
| `is_flaky_recovery` | `true` only for the first successful attempt that recovers an earlier negative attempt with the same repository and `run_id`. |
| `url` | Server-validated GitHub Actions run/attempt URL, or the empty string. |

IDs are strings because GitHub identifiers can exceed JavaScript's safe integer
range. Timestamp fields serialize as RFC 3339 UTC strings when present and
`null` when the normalized value is missing. The `status` deprecation applies
only to run evidence; collection `status` and `GET /healthz` remain canonical.

The server retains a GitHub URL only when its HTTPS origin, repository, run ID,
attempt path, and absence of credentials/query/fragment match the configured
policy. The embedded browser independently validates `run_url_origin` and the
Actions-run path before rendering it as a link. Fixture IDs are synthetic, so
fixture evidence always uses an empty `url`.

### Read-only evidence boundary

Collection requests only the bounded GitHub Actions run-list and attempt
metadata represented above. Pipe Pulse does not fetch workflow logs, artifacts,
job output, or repository/workflow source contents, and it never reruns,
cancels, dispatches, or otherwise mutates a workflow.

## Runtime configuration

| Variable | Meaning | Default |
| --- | --- | --- |
| `PIPE_PULSE_PROFILE` | Closed runtime profile: `demo` or `personal` | `demo` |
| `PIPE_PULSE_ADDR` | HTTP listen address | `127.0.0.1:8080` |
| `PIPE_PULSE_CONTAINER` | Compose-owned internal-bind marker | `false` |
| `PIPE_PULSE_REPOSITORIES` | Personal-only comma-separated `owner/repo` names | required in personal mode |
| `GITHUB_TOKEN` | Personal-only environment token source | exactly one token source required |
| `GITHUB_TOKEN_FILE` | Personal-only owner-readable token file | exactly one token source required |
| `PIPE_PULSE_GITHUB_API_URL` | GitHub API base URL for tests/GHE | `https://api.github.com` |
| `PIPE_PULSE_GITHUB_API_VERSION` | REST version accepted by GitHub/GHES | `2026-03-10` |
| `PIPE_PULSE_GITHUB_WEB_URL` | HTTPS origin allowed for outbound run links | inferred from API URL |
| `PIPE_PULSE_DB_PATH` | Personal-only persistent SQLite file contract | required in personal mode |
| `PIPE_PULSE_REFRESH_INTERVAL` | Planned background refresh interval | `5m` |
| `PIPE_PULSE_REFRESH_JITTER` | Planned scheduling jitter | `30s` |
| `PIPE_PULSE_STALE_AFTER` | Planned last-known-good limit | `15m` |
| `PIPE_PULSE_RETENTION_DAYS` | Planned normalized-history retention | `180` |

Profile semantics and the transitional status of persistence and background
refresh are specified in [Operating profiles](operating-profiles.md).
