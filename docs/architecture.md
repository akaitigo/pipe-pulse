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

- In the default `demo` profile, deterministic bundled fixture data keeps the
  dashboard available offline. Synthetic fixture runs never claim a real
  GitHub run URL. Credential-bearing or GitHub endpoint settings conflict with
  this profile and fail before startup.
- In the explicitly selected `personal` profile, the GitHub collector reads
  Actions run metadata for each configured `owner/repo` value using exactly one
  read-only token source.

A repository-level error becomes a warning. Other repositories still
contribute to the snapshot. Structured collection coverage keeps every
configured repository visible as complete, partial, or failed; a failed
repository receives zero-value display metrics without contributing fabricated
evidence to the overall calculation. The top-level `source` identifies fixture
or GitHub collection; the API reserves `mixed` for a future explicit fallback mode.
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
- `GET /api/v1/dashboard?window_days=7|30|90` returns the current snapshot;
  omission preserves the 90-day default.
- `/` serves the dashboard assets embedded in the binary.

The shared response schema is specified in [Dashboard API contract](api-contract.md).
The UI receives the calculated response only. It never receives the GitHub
token and does not call GitHub's API directly. It renders a workflow-run link
only when its HTTPS origin exactly matches the server-provided, operator-derived
`run_url_origin` and its path has the expected Actions-run shape.

Collection timestamps distinguish work start and completion from the selected
half-open UTC evidence window. The supported rolling widths are 7, 30, and 90
days. Per-repository listed and eligible counts, cap
truncation, and redacted warnings allow callers to distinguish a healthy empty
repository from missing evidence. Cached reads retain the original timestamps.

## Runtime and deployment

The runtime has two closed profiles. `demo` is the default and always uses
bundled fixtures without credentials, external collection, or persistence.
`personal` must be selected explicitly and requires an explicit repository
allowlist, exactly one read-only token source, loopback ingress, and a
persistent database path. A token's mere presence never selects a profile. See
[Operating profiles](operating-profiles.md) for the full contract and the
native-versus-Compose loopback boundary.

The transitional implementation still keeps source data and calculated
snapshots in process memory; GitHub remains the source of truth. A short
one-minute cache is partitioned by observation-window width. Collection remains
serialized, so concurrent browser requests for the same width share one
immutable snapshot without multiplying GitHub API work or mixing evidence from
another width. SQLite persistence and a request-independent
refresh coordinator are explicitly tracked work and must not be inferred from
their validated configuration fields. The single binary listens on
`127.0.0.1:8080` by default. The container runs as a non-root user with no Linux
capabilities and works with a read-only root filesystem.

The current Compose service is demo-only and publishes only to host loopback.
A native personal process is restricted to an explicit loopback address. Any
future network-visible or shared deployment requires a separate authenticated
ingress design; it is not enabled by a generic address override.

## Deliberate MVP constraints

- No workflow rerun, cancellation, dispatch, or repository mutation.
- No workflow logs, artifacts, source code, or secret values.
- No end-user authentication or multi-tenant isolation.
- No durable history or cross-snapshot trends.
- No opaque or AI-generated health judgment.

These constraints keep least privilege and metric correctness testable before
adding persistence, a GitHub App installation flow, and trend analysis.
