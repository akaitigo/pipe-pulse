# Changelog

All notable changes to Pipe Pulse will be documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Explicit `demo` and `personal` runtime profiles, owner-only token-file input,
  and validated refresh, staleness, database, and retention contracts.
- Structured collection coverage with explicit complete, partial, failed,
  clean-empty, truncation, observation-window, and cache-freshness semantics.
- Explainable score breakdowns, latest-eligible and open-failure diagnostics,
  plus bounded per-attempt run evidence with precision-safe string IDs,
  nullable timestamps, and first-recovery flaky markers.
- Initial read-only GitHub Actions reliability dashboard with live GitHub and
  deterministic fixture modes.
- Success rate, duration and queue percentiles, flaky rerun recovery, MTTR,
  and a transparent composite score over a bounded 90-day observation window.
- Embedded responsive web UI, container image, CI checks, and operating docs.

### Deprecated

- Run evidence now uses `conclusion` as its canonical result field. `status`
  remains as a compatibility alias with the same value for existing clients.

[Unreleased]: https://github.com/akaitigo/pipe-pulse/commits/main
