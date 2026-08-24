# Pipe Pulse

Pipe Pulse is a read-only reliability dashboard for GitHub Actions. It turns
workflow history into explainable signals for teams that need to answer a few
simple questions across many repositories:

- Is CI healthy enough to trust today?
- Which repository is slow, flaky, or taking too long to recover?
- Is a rerun hiding a real failure pattern?
- Which exact workflow run should an engineer inspect next?

The MVP deliberately avoids AI-generated diagnoses. Every number is derived
from visible workflow metadata with a documented formula, and in GitHub mode
every problem can link back to the corresponding GitHub Actions run.

## What the dashboard measures

| Signal | MVP definition |
| --- | --- |
| Success rate | Successful eligible runs divided by all eligible runs |
| Duration p50 / p95 | Nearest-rank percentile of `updated_at - run_started_at` |
| Queue p50 / p95 | Nearest-rank percentile of `run_started_at - created_at` |
| Flaky recovery | One recovery per GitHub workflow run when a failed attempt is followed by a successful attempt |
| MTTR | Mean time from the first negative run in a failure episode to the next success for the same workflow, event, and branch |
| Health score | A transparent 0–100 blend of success rate, flakiness, and p95 queue time |

Eligible runs are completed runs whose conclusion is `success` or one of
`failure`, `timed_out`, `cancelled`, `startup_failure`, `stale`, and
`action_required`. Neutral and skipped runs are excluded. The score is:

```text
round(
  70 * success_rate
  + 20 * (1 - min(flaky_recoveries / negative_runs, 1))
  + 10 * (1 - min(p95_queue_seconds / 600, 1))
)
```

It is `0` when there are no eligible runs. See [Metric definitions](docs/metrics.md)
for grouping, ordering, missing-data, and percentile details.

The API exposes the success, flaky, and queue point contributions beside each
score, together with eligible/negative counts. Repository entries additionally
report the latest eligible conclusion and number of still-open failure episodes,
plus up to 20 newest eligible attempts as inspectable evidence. GitHub run and
workflow IDs are JSON strings so browser clients do not lose integer precision;
each evidence record carries its attempt, conclusion, trigger, branch,
abbreviated commit, nullable timestamps, queue and duration values,
flaky-recovery marker, and a run URL that both the server and browser validate
before rendering a link.

## Architecture

```text
GitHub Actions API ─┐
                    ├─> collector -> normalized runs -> metrics -> JSON API -> embedded UI
Bundled fixtures ───┘                                      |
                                                          └─> validated run links (GitHub mode)
```

The Go binary serves both the dashboard API and its embedded browser UI on port
`8080`. Its default `demo` profile always uses deterministic fixtures, so the
project remains demonstrable offline. The explicitly selected `personal`
profile requests only GitHub Actions metadata for the configured repositories;
the mere presence of a token never changes profiles. GitHub collection observes
the previous 90 days, capped at 300 listed runs per repository, and reuses a
snapshot briefly so browser refreshes do not multiply API traffic. One
repository failing does not erase successful results from the others; the
response reports partial failures as warnings.

More detail is available in [Architecture](docs/architecture.md) and the
[Dashboard API contract](docs/api-contract.md).

## Quick start: safe demo

Prerequisites are the Go version declared in `go.mod`, or Docker with Compose
v2.

```bash
make run-demo
```

Open <http://localhost:8080>. You can also verify the service directly:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/dashboard
```

No GitHub credentials or network connection are required in demo mode.
Fixture runs are deliberately synthetic, so their run entries are not
outbound links to fabricated GitHub run IDs. Their API evidence uses an empty
`url`; the browser renders only links that pass the server-declared HTTPS
GitHub origin and Actions-run path checks.

Docker Compose is deliberately demo-only on this development computer:

```bash
docker compose up --build
```

It publishes only to host loopback and does not pass GitHub credentials into
the container.

## Personal profile preview

Create a fine-grained personal access token that can read Actions metadata for
only the repositories you intend to inspect. `Metadata: Read` and
`Actions: Read` are sufficient; write permissions are neither needed nor used.

```bash
export PIPE_PULSE_PROFILE='personal'
export GITHUB_TOKEN='github_pat_...'
export PIPE_PULSE_REPOSITORIES='owner/repository,owner/another-repository'
mkdir -p "$PWD/data"
export PIPE_PULSE_DB_PATH="$PWD/data/pipe-pulse.db"
make run
```

Prefer `GITHUB_TOKEN_FILE` over `GITHUB_TOKEN` for unattended use; set exactly
one. The file must be a non-empty regular file readable only by its owner. The
personal profile currently preserves the MVP's synchronous, in-memory
collection behavior. It is not yet the completed hands-off deployment: SQLite
persistence and background refresh are tracked by Issues
[#7](https://github.com/akaitigo/pipe-pulse/issues/7) and
[#9](https://github.com/akaitigo/pipe-pulse/issues/9). See
[Operating profiles](docs/operating-profiles.md) before using it.

## Configuration

| Variable | Meaning | Default |
| --- | --- | --- |
| `PIPE_PULSE_PROFILE` | Closed runtime profile: `demo` or `personal` | `demo` |
| `PIPE_PULSE_ADDR` | HTTP listen address inside the process | `127.0.0.1:8080` |
| `PIPE_PULSE_CONTAINER` | Compose-owned container bind marker; do not set for native use | `false` |
| `PIPE_PULSE_REPOSITORIES` | Personal-only comma-separated `owner/repo` values | required in personal mode |
| `GITHUB_TOKEN` | Personal-only fine-grained, read-only GitHub token | exactly one token source required |
| `GITHUB_TOKEN_FILE` | Personal-only owner-readable token file | exactly one token source required |
| `PIPE_PULSE_GITHUB_API_URL` | API base URL for tests or GitHub Enterprise | `https://api.github.com` |
| `PIPE_PULSE_GITHUB_API_VERSION` | REST API version supported by the target GitHub deployment | `2026-03-10` |
| `PIPE_PULSE_GITHUB_WEB_URL` | HTTPS web origin allowed for workflow-run links | inferred from the API URL |
| `PIPE_PULSE_DB_PATH` | Personal-only persistent SQLite file contract | required in personal mode |
| `PIPE_PULSE_REFRESH_INTERVAL` | Planned background refresh interval | `5m` |
| `PIPE_PULSE_REFRESH_JITTER` | Planned maximum scheduling jitter | `30s` |
| `PIPE_PULSE_STALE_AFTER` | Planned last-known-good staleness limit | `15m` |
| `PIPE_PULSE_RETENTION_DAYS` | Planned normalized-history retention | `180` |
| `PIPE_PULSE_PORT` | Compose-only host port | `8080` |

Personal-only settings are rejected in demo mode, so a token can never
implicitly turn the safe default into networked collection. The custom API URL
and version are operator-controlled. They must match a
trusted GitHub deployment or test endpoint; older GitHub Enterprise Server
versions may require `2022-11-28`. Token-bearing API traffic requires HTTPS,
except for an explicit loopback test endpoint. GitHub Enterprise deployments
whose API and web UI use different hosts must set `PIPE_PULSE_GITHUB_WEB_URL`
to the UI's HTTPS origin so outbound run links remain usable and constrained.
All duration and storage settings are validated now, but persistence and
scheduled refresh are not claimed until their linked Issues are complete.

## Development

```bash
make help
make check
make docker-build
```

`make check` verifies formatting, runs `go vet` and tests, and builds
`./cmd/pipe-pulse`. CI runs the same checks and also builds the container image.
See [CONTRIBUTING.md](CONTRIBUTING.md) for the multi-PC branch and Draft PR
workflow.

## Security and privacy

Pipe Pulse is read-only: it does not rerun, cancel, dispatch, mutate, or
otherwise modify workflows. Collection does not request workflow logs,
artifacts, job output, or repository/workflow source contents. It reads only
the bounded Actions run and attempt metadata needed for the documented
evidence and metrics. The server receives the token; the embedded UI does not.
Repository names, workflow names, commit identities, timestamps, and run URLs
can still be sensitive metadata, and the MVP has no end-user authentication.
Keep it local or put an authenticated TLS reverse proxy in front of it before
sharing it.

See [Security and privacy boundaries](docs/security-and-privacy.md) and
[SECURITY.md](SECURITY.md) before using private-repository data.

## Roadmap

- **MVP:** explicit demo and personal profiles, multi-repository collection, transparent
  metrics, warnings for partial failures, and deep links to workflow runs.
- **v1.0.0 completion:** persisted snapshots, rate-aware background refresh,
  failure-first diagnostics, trend and regression views, and operational
  observability.
- **Later:** evidence-backed failure clustering and optional explanations that
  always retain the underlying runs and calculations. A GitHub App and webhooks
  are reconsidered only if the single-operator polling boundary changes.

Workflow mutation and opaque health scoring are intentionally outside the
roadmap.

## License

[MIT](LICENSE)
