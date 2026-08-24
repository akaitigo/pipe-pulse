# Contributing

Pipe Pulse values small, reviewable changes and reproducible handoffs. The MVP
is read-only, metric calculations are deterministic, and GitHub remains the
source of truth.

## Before making a change

1. Open or choose one focused GitHub issue.
2. Fetch current remote state with `git fetch --prune`.
3. Create one issue branch, such as `feat/42-trend-view` or
   `fix/57-pagination-warning`.
4. Read [the API contract](docs/api-contract.md),
   [metric definitions](docs/metrics.md), and the relevant tests.

Do not commit directly to `main`. Avoid adding a production dependency unless
it materially improves correctness, security, or maintainability.

## Multi-PC workflow

GitHub is the handoff point between computers. Do not rely on an unpushed
branch, stash, local database, fixture cache, or `.env` file existing on the
other machine.

- Work on a given branch from only one PC at a time.
- Push a WIP commit before moving to the other PC.
- Open a Draft PR early so the active work is visible.
- Add a short `Current` / `Next` note to the PR before handing off.
- On the receiving PC, run `git fetch --prune`, switch to the remote branch,
  and verify its head before editing.
- Keep generated state and credentials local; provide scripts, fixtures, and
  `.env.example` entries that recreate what the change needs.

WIP commits can be cleaned up when the PR is ready, but they are safer than a
stash that exists on only one computer. Never force-push from one PC without
first confirming the other has no unpushed work on that branch.

## Local verification

Run the complete check before requesting review:

```bash
make check
```

For changes that affect packaging, also run:

```bash
make docker-build
docker compose up
```

Verify the fixture-only `demo` profile and the explicitly selected `personal`
profile when collection behavior changes. Tests must prove that credentials do
not select or network-enable demo implicitly. They should also cover success,
partial repository failure, pagination, malformed upstream data, and
retry/flakiness ordering as relevant.

Use `make run-demo` when switching from personal work: it removes every
personal-only variable for the child process instead of relying on the current
shell to be clean.

## Metric and API changes

Metric changes need deterministic table-driven tests and an update to
`docs/metrics.md`. Schema, semantics, or nullability changes need an update to
`docs/api-contract.md` in the same pull request. Keep the UI and backend on the
same contract.

Never replace evidence with an opaque score. A user must be able to understand
the formula and follow a result to the underlying workflow run.

## Security checklist

- Use the minimum GitHub permissions: `Metadata: Read` and `Actions: Read`.
- Never log a token, authorization header, or secret-bearing URL.
- Treat all repository and workflow strings as untrusted input.
- Preserve repository-level warnings instead of silently returning zeros.
- Do not add workflow mutation, logs, artifacts, or code access to an unrelated
  change.

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).
