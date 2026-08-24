# Operating profiles

Pipe Pulse has two explicit operating profiles. The profile is a security and
data-lifecycle boundary, not a shorthand for whether a token happens to be
present. An omitted profile selects `demo`; configuration that contradicts the
selected profile must fail before the HTTP server starts.

## Profile contract

| Profile | Intended use | Source and credentials | Ingress | Persistence and refresh | Current status |
| --- | --- | --- | --- | --- | --- |
| `demo` (default) | A safe local demonstration, including on this development PC | Deterministic bundled fixtures; no token and no GitHub request | Local dashboard only | No database, volume, or background refresh | Ready for offline demonstration |
| `personal` | One operator on their own trusted PC | GitHub Actions metadata for explicitly named repositories; one read-only token source | Native processes bind to loopback; Compose publishes only to host loopback | SQLite-backed history and background refresh are required by the completed profile | Transitional in this change; not yet hands-off production-ready |

The browser always talks to the local Pipe Pulse server. It never receives a
GitHub token and never calls the GitHub API directly.

### Demo

`demo` is deliberately boring and reproducible:

- It is the default when no profile is selected.
- It always constructs the fixture collector. Collector selection must not
  change merely because a token exists in the parent shell.
- Token environment variables and token-file configuration are incompatible
  with this profile. A mismatch fails closed instead of silently contacting
  GitHub or silently discarding a credential.
- It performs no outbound GitHub, DNS, webhook, or other external collection
  traffic. Local HTTP traffic between the browser and the embedded dashboard is
  not external collection traffic.
- It does not open a database or mount a persistent data volume. Process state
  is disposable.
- Fixture run identifiers are synthetic and fixture run URLs remain empty; the
  UI must not present them as links to real GitHub runs.

Changing GitHub API endpoint settings must never turn `demo` into a networked
mode. Tests for the profile should use an endpoint that records requests and
assert that it receives none.

### Personal

`personal` is for a single operator on a trusted personal computer. It is not a
shared-hosting or multi-user mode.

- The profile must be selected explicitly.
- The repository list is mandatory and contains explicit `owner/repository`
  values. Demo repository defaults must not fill an empty personal list.
- The token is supplied by exactly one of `GITHUB_TOKEN` or
  `GITHUB_TOKEN_FILE`. Supplying both is an error even if their contents match.
- The token should be a fine-grained PAT restricted to the configured
  repositories with `Metadata: Read` and `Actions: Read`; write permissions are
  neither required nor used.
- A token file must be a bounded, non-empty regular file with no group or other
  permissions. Mount it read-only when using a container. Its contents, and the
  resulting `Authorization` header, must never appear in logs, errors, API
  responses, browser assets, screenshots, or persisted data.
- A native process must use an explicit loopback listen address. An
  unauthenticated dashboard containing private engineering metadata must not be
  exposed on a LAN interface.

Environment-token support is convenient but exposes the secret to more process
and container inspection surfaces. A permission-restricted token file is the
preferred unattended-operation input. Neither input changes the product's
read-only GitHub boundary.

## Current delivery state

The `personal` profile introduced by this change is a transitional contract.
GitHub collection remains synchronous and request-driven, apart from the short
process-local snapshot cache. There is no durable history, restart recovery,
last-known-good store, scheduled refresh, or readiness decision based on
snapshot age. A process restart loses its cached snapshot.

Consequently, this change must not be described as completed hands-off personal
operation. That requires both:

1. The SQLite store, transactional migrations, dedicated writable volume, and
   restart recovery tracked by [Issue #7](https://github.com/akaitigo/pipe-pulse/issues/7).
2. The refresh coordinator, interval and jitter scheduling, last-known-good
   behavior, staleness policy, and readiness semantics tracked by
   [Issue #9](https://github.com/akaitigo/pipe-pulse/issues/9).

Refresh interval, jitter, maximum staleness, database path, and retention values
defined during this stage reserve and validate that future contract. Until the
corresponding implementation issues land, those values do not imply that a
database is opened, a refresh goroutine is running, or retention is being
enforced.

### Planned Store and RefreshCoordinator boundary

The completed personal runtime will separate four responsibilities:

```text
GitHub collector -> RefreshCoordinator -> Store -> snapshot reader -> HTTP API
                         |                  |
                         |                  `- normalized evidence and snapshots
                         `- schedule, jitter, singleflight, and shutdown
```

- `Collector` reads bounded, read-only upstream evidence. It does not decide
  scheduling or persistence.
- `RefreshCoordinator` owns when collection starts, ensures only one refresh is
  active, applies interval and jitter, and stops cleanly. It does not serve
  browser requests.
- `Store` commits normalized evidence, collection results, and snapshots
  transactionally. It never stores the GitHub token, authorization headers, raw
  API payloads, workflow logs, artifacts, or repository source.
- The HTTP path reads an immutable current or last-known-good snapshot. Browser
  traffic must not initiate GitHub collection once the coordinator is in use.

These are planned boundaries, not claims that `Store` or `RefreshCoordinator`
exists in the transitional implementation.

## Docker Compose boundary

Loopback has different meanings across the host and a container network:

- A native personal process binds directly to a loopback address such as
  `127.0.0.1:8080` or `[::1]:8080`.
- A container may need to listen on its container interface so Docker can
  forward the port. Compose must publish that port on host loopback only, for
  example `127.0.0.1:8080:8080`. A container-internal `:8080` is not permission
  to publish `0.0.0.0:8080` on the host.
- Host-loopback publication is an ingress boundary, not authentication and not
  proof of container-network isolation. Do not attach untrusted containers to
  the same network.
- `demo` has no token mount and no persistent volume. The future completed
  `personal` service mounts the token file read-only and gives only the SQLite
  data location a dedicated writable volume while retaining a read-only root
  filesystem.

The personal Compose deployment is not complete until the store and coordinator
issues above are implemented and tested. The current host-loopback mapping does
not create persistence or background operation by itself.

## Snapshot time vocabulary

All snapshot times are UTC instants. They describe different events and must not
be substituted for one another:

- **Collection started**: when one collection cycle begins, before the first
  repository request.
- **Collection completed**: when the final repository result for that cycle has
  been accepted, including a documented partial or failed result. It measures
  the end of work, not whether the result was successful.
- **Observation from / observation to**: the logical evidence window evaluated
  by the cycle. The intended interval is half-open, `[from, to)`, and is distinct
  from the wall-clock duration of collection.
- **Generated**: when a particular immutable snapshot value is materialized.
  The synchronous coverage implementation samples `generated_at` when assembly
  finishes, so it equals that snapshot's collection completion time. It is an
  identity timestamp, not proof that every repository succeeded and not a
  substitute for repository-level last success.
- **Persisted**: when the transaction containing that snapshot commits. It is
  absent until a store exists and must never be invented for an in-memory
  snapshot.
- **Last success**: the completion time of the newest collection that satisfied
  the documented success rule for its scope. A failed refresh does not advance
  it. For a partial cycle, repository-level success may advance independently
  while an all-repositories success time does not.

The API must expose absent or unknown times as absent values, not as zero time or
the current request time. In particular, `generated_at` must not be relabeled as
`last_success_at`, and serving an old snapshot must not make it appear newly
collected.

## Why there is no GitHub App or webhook

The present use case is one operator, an explicit repository allowlist, and
read-only polling. A fine-grained PAT has a smaller implementation and hosting
surface than an installation flow and webhook receiver. Webhooks would also add
public ingress, signature verification, replay protection, delivery deduplication,
ordering, and reconciliation requirements; they would not remove the need for
periodic reconciliation.

Reconsider a GitHub App and webhooks when one or more of these conditions becomes
real:

- multiple operators, tenants, or shared hosting;
- organization-wide or dynamically changing repository enrollment;
- installation-scoped credentials and centralized rotation are needed;
- freshness objectives cannot be met by rate-aware polling;
- near-real-time event processing is worth the public webhook and operational
  security surface.

Any such change requires a new threat model. It must not broaden this profile's
read-only workflow boundary implicitly.
