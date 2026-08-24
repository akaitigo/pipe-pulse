# Dashboard API contract

## `GET /healthz`

Returns `200 OK` with:

```json
{"status":"ok"}
```

## `GET /api/v1/dashboard`

Returns the current reliability snapshot:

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
      "listed_runs": 20,
      "eligible_runs": 20,
      "truncated": false,
      "latest_completed_at": "2026-08-24T09:53:10Z",
      "warning": null
    }
  ],
  "overall": {
    "score": 88,
    "total_runs": 42,
    "success_rate": 0.9048,
    "flaky_recoveries": 2
  },
  "repositories": [
    {
      "full_name": "akaitigo/open-pos",
      "score": 91,
      "total_runs": 20,
      "successful_runs": 18,
      "failed_runs": 2,
      "success_rate": 0.9,
      "p50_duration_seconds": 180,
      "p95_duration_seconds": 420,
      "p50_queue_seconds": 8,
      "p95_queue_seconds": 26,
      "flaky_recoveries": 1,
      "mttr_seconds": 780,
      "runs": [
        {
          "workflow_name": "CI",
          "status": "success",
          "started_at": "2026-08-24T09:50:00Z",
          "duration_seconds": 190,
          "url": "https://github.com/akaitigo/open-pos/actions/runs/1"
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
- `latest_completed_at` is the newest normalized completed attempt, including a
  neutral conclusion, and is `null` when none was observed. Eligibility remains
  a separate metric-coverage count. `warning` is `null` for complete collection
  and a redacted message otherwise.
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
- `runs` is newest first and bounded to the 20 most recent eligible completed
  runs. Neutral, skipped, queued, and in-progress runs are omitted.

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
