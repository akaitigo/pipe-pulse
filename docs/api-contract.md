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
  "generated_at": "2026-08-24T10:00:00Z",
  "source": "github",
  "run_url_origin": "https://github.com",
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
