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
  "source": "fixture",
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
- A repository failure must not fail the whole response. It is reported in
  `warnings`, while successfully collected repositories remain available.
- `runs` is newest first and bounded to the 20 most recent completed runs.

## Runtime configuration

| Variable | Meaning | Default |
| --- | --- | --- |
| `PIPE_PULSE_ADDR` | HTTP listen address | `:8080` |
| `PIPE_PULSE_REPOSITORIES` | Comma-separated `owner/repo` names | demo repositories |
| `GITHUB_TOKEN` | Optional fine-grained read-only token | fixture mode |
| `PIPE_PULSE_GITHUB_API_URL` | GitHub API base URL for tests/GHE | `https://api.github.com` |
