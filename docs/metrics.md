# Metric definitions

Pipe Pulse metrics are deterministic transformations of the workflow runs in a
snapshot. The dashboard does not infer failure causes and does not hide its
weights. This document is the normative MVP calculation contract.

## One analysis per scope

The dashboard calls `metrics.Analyze` once for the combined snapshot and once
for each repository. Each call filters and orders one immutable run set, then
returns the summary, score breakdown, newest eligible attempt, ordered eligible
evidence, flaky-recovery markers, MTTR, and open failure-episode count together.
API fields for a scope therefore do not come from independently recalculated
metric subsets.

`metrics.Calculate` is a compatibility wrapper around `Analyze`. It does not
define a second calculation path.

## Run eligibility

A run is eligible only when it is completed and has one of these conclusions:

- Positive: `success`
- Negative: `failure`, `timed_out`, `cancelled`, `startup_failure`, `stale`,
  or `action_required`

Runs concluded as `neutral` or `skipped` are excluded, as are queued or
in-progress runs. Excluded runs do not enter denominators, percentile samples,
flaky recovery detection, or MTTR episodes.

GitHub mode requests runs created during the previous 90 days and caps the list
at 300 runs per repository before expanding bounded rerun-attempt metadata. All
metrics use the eligible completed runs actually present in that collected
snapshot. Therefore the observation window, collection cap, and generated
timestamp are part of the evidence for interpreting a value.

## Success rate

```text
success_rate = successful_runs / eligible_runs
```

The value is in the inclusive range `0..1`. When there are no eligible runs,
the rate is `0` and the health score is also `0`.

## Duration and queue percentiles

For each eligible normalized run:

```text
duration_seconds = updated_at - run_started_at
queue_seconds    = run_started_at - created_at
```

Missing `run_started_at` or `updated_at` values fall back to the preceding
timestamp. Zero or reversed timestamp pairs are then clamped to zero rather
than converted into negative durations. An upstream timestamp string that
cannot be parsed fails that repository collection visibly through `warnings`
and does not enter the snapshot. Values are non-negative integer seconds.

Pipe Pulse uses the nearest-rank percentile. For `N` samples sorted ascending,
the one-based rank for percentile `p` is:

```text
rank = ceil(p * N)
```

The rank is clamped to `1..N`; no interpolation occurs. Thus p50 and p95 remain
actual observed values. When no valid sample exists, the metric uses `0`.

## Flaky recoveries

Attempts are grouped by repository and GitHub workflow run ID, then ordered by
attempt and completion time. A run contributes exactly one flaky recovery when
at least one negative eligible attempt precedes a successful eligible attempt
for that same run ID.

Two independently triggered runs at the same commit are not treated as a
retry. GitHub preserves the run ID and increments `run_attempt` when the
**Re-run jobs** operation is used; Pipe Pulse uses that identity instead of
guessing from a shared workflow name or commit SHA.

Only the first success that follows an earlier negative in the group is marked
`is_flaky_recovery: true` in run evidence. Additional reruns in that group do
not increase the count or receive the marker. Thus a
failure-success-failure-success sequence contributes and marks only its first
recovery. A success followed by a later negative attempt has no effect on the
already-counted group.

The repository's flakiness ratio used by the score is:

```text
min(flaky_recoveries / negative_runs, 1)
```

When `negative_runs` is zero, this ratio is `0`.

## Mean time to recovery (MTTR)

Runs are grouped by this exact failure-episode key:

```text
repository
+ (workflow_id when non-zero, otherwise workflow_name)
+ event
+ head_branch
```

They are then ordered chronologically by completion time, run ID, and attempt.
A failure episode starts at the first negative eligible run after a success (or
at the first observed run) and continues through consecutive negative eligible
runs. The next success for the same key closes the episode:

```text
episode_recovery_seconds = successful_run_time - first_negative_run_time
```

MTTR is the arithmetic mean of all closed episode recovery values in the
snapshot. A still-open failure episode is not assigned an invented recovery
time. `open_failure_episodes` is the number of keyed groups that end with such
an episode. `mttr_seconds` is `null` when no observed episode has a later
successful run.

The implementation uses run completion timestamps consistently for episode
ordering and recovery duration. Timestamp ties use a stable run identifier so
the result is deterministic. A success on an unrelated pull-request branch or
trigger type never closes another group's failure episode.

## Latest eligible state

`latest_eligible_conclusion` and the repository object's
`latest_completed_at` describe the same newest eligible attempt. The conclusion
is nullable when none exists, and the timestamp is nullable when that attempt
has no normalized completion time. This is a metric diagnostic, not a
collection-freshness timestamp; the similarly named field under
`repository_collection` has a broader meaning documented in the API contract.

## Health score

Each repository receives an integer score in the inclusive range `0..100`:

```text
success_component = 70 * success_rate
flaky_component   = 20 * (1 - min(flaky_recoveries / negative_runs, 1))
queue_component   = 10 * (1 - min(p95_queue_seconds / 600, 1))

score = round(success_component + flaky_component + queue_component)
```

The API exposes those inputs as `score_breakdown`:

```text
success_points = success_component
flaky_points   = flaky_component
queue_points   = queue_component
negative_runs = count of negative eligible runs
eligible_runs = count of all eligible runs
```

The three point fields are JSON numbers and are not separately rounded before
the final score is calculated. The score is the rounded, `0..100`-clamped sum
of those points. When there are no eligible runs, the score and every numeric
field in `score_breakdown` are `0`.

The weights make the tradeoff explicit: success contributes 70%, recoveries
that indicate rerun flakiness 20%, and p95 queue delay up to ten minutes 10%.
A p95 queue of ten minutes or more contributes zero queue points.

The overall snapshot applies the same formula to the combined eligible runs,
not an unweighted average of repository scores. This prevents a nearly empty
repository from having the same influence as a busy one.

## Changing a metric

A pull request that changes a formula, eligible conclusion, grouping key, or
ordering rule must update all of the following together:

1. Calculation tests and deterministic fixtures.
2. This document.
3. `docs/api-contract.md` if a field or nullability changes.
4. Dashboard labels or explanations affected by the change.

Historical values calculated by another formula must never be silently
presented as comparable after persistence is introduced.
