# Architecture

Pipe Pulse is one Go process with a deliberately narrow read-only boundary. It
collects completed GitHub Actions run metadata, normalizes it, calculates a
snapshot, and serves that snapshot through a JSON API and embedded web UI.

## Data flow

```text
                  ┌─────────────────────┐
                  │ GitHub Actions API  │
                  └──────────┬──────────┘
                             │ read-only workflow-run metadata
┌──────────────────┐         │
│ Bundled fixtures │─────────┤
└──────────────────┘         v
                       ┌───────────┐
                       │ Collector │  pagination, bounded inputs,
                       └─────┬─────┘  per-repository warnings
                             v
                       ┌────────────┐
                       │ Normalizer │  timestamps, conclusions,
                       └─────┬──────┘  workflow/commit identity
                             v
                       ┌─────────┐
                       │ Metrics │  deterministic pure calculations
                       └────┬────┘
                            v
                 ┌──────────────────────┐
                 │ Dashboard HTTP API   │
                 └──────────┬───────────┘
                            v
                 ┌──────────────────────┐
                 │ Embedded browser UI  │──> GitHub workflow-run links
                 └──────────────────────┘
```

## Components and boundaries

### Collector

The collector chooses one source at startup:

- Without `GITHUB_TOKEN`, deterministic bundled fixture data keeps the demo
  available offline. Synthetic fixture runs never claim a real GitHub run URL.
- With `GITHUB_TOKEN`, the GitHub collector reads Actions run metadata for each
  configured `owner/repo` value.

A repository-level error becomes a warning. Other repositories still
contribute to the snapshot. The top-level `source` identifies fixture or GitHub
collection; the API reserves `mixed` for a future explicit fallback mode.
Authentication headers and tokens must never appear in logs or API errors.

For a rerun, GitHub's repository-wide list response retains the original run's
`created_at` while exposing the latest attempt's other timestamps. The
collector therefore reads the attempt endpoints for rerun records—including
the latest attempt—before calculating queue time or flakiness. Attempt requests
and pagination are bounded, and redirects or pagination links may not cross the
configured API origin.

### Normalization and metrics

GitHub's transport representation is converted into a small internal run
record before calculation. Metric functions operate on these records rather
than making network requests. This separation keeps edge cases reproducible
with fixtures and table-driven tests. The formulas and ordering rules are
specified in [Metric definitions](metrics.md).

### HTTP API and embedded UI

The server owns both surfaces:

- `GET /healthz` is a shallow process-health endpoint.
- `GET /api/v1/dashboard` returns the current snapshot.
- `/` serves the dashboard assets embedded in the binary.

The shared response schema is specified in [Dashboard API contract](api-contract.md).
The UI receives the calculated response only. It never receives the GitHub
token and does not call GitHub's API directly. It renders a workflow-run link
only when its HTTPS origin exactly matches the server-provided, operator-derived
`run_url_origin` and its path has the expected Actions-run shape.

## Runtime and deployment

The MVP requires no external database or queue. Source data and calculated
snapshots are process-local and replaceable; GitHub remains the source of
truth. A short one-minute in-memory cache serializes collection and prevents
concurrent browser requests from multiplying GitHub API work. The single binary
listens on `127.0.0.1:8080` by default. The container runs as a non-root user
with no Linux capabilities and works with a read-only root filesystem.

The Compose profile and native default both publish only to loopback. A direct
native process can opt into another `PIPE_PULSE_ADDR`; operators are responsible
for adding an authenticated reverse proxy when metadata becomes network-visible.

## Deliberate MVP constraints

- No workflow rerun, cancellation, dispatch, or repository mutation.
- No workflow logs, artifacts, source code, or secret values.
- No end-user authentication or multi-tenant isolation.
- No durable history or cross-snapshot trends.
- No opaque or AI-generated health judgment.

These constraints keep least privilege and metric correctness testable before
adding persistence, a GitHub App installation flow, and trend analysis.
