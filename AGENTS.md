# Pipe Pulse contribution guide

## Product boundary

Pipe Pulse is a focused reliability dashboard for GitHub Actions. The MVP must
stay read-only: it may fetch workflow metadata, but it must not rerun, cancel,
or modify workflows or repositories.

## Engineering rules

- Keep the Go backend dependency-free unless a dependency materially improves
  correctness.
- Keep metric calculations deterministic and independently testable.
- Never log GitHub tokens or request authorization headers.
- Keep the default `demo` profile fixture-only; credentials must never select a
  networked profile implicitly.
- Treat GitHub as the source of truth; local cache files and secrets must be
  ignored.
- Add tests for success, partial failure, pagination, and retry/flakiness logic.
- Run `make check` before publishing changes.

## API contract

The shared API contract is documented in `docs/api-contract.md`. Backend and UI
changes must preserve it or update the contract in the same pull request.
