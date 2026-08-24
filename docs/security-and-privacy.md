# Security and privacy boundaries

Pipe Pulse handles a GitHub bearer token and potentially private repository
metadata. Its MVP reduces risk through least privilege and a read-only product
boundary, but it is not an authenticated multi-user service.

## Data accessed

The explicitly selected `personal` profile reads only the GitHub Actions
workflow-run metadata needed for the dashboard, including repository and
workflow identity, conclusion, commit identity, timestamps, and the GitHub run
URL. The default `demo` profile always uses local fixtures and makes no GitHub
request. Neither profile needs:

- Repository source code or file contents
- Workflow logs or artifacts
- Commit patches
- GitHub secrets or environment values
- Permission to rerun, cancel, dispatch, or edit workflows

Use a fine-grained token restricted to the smallest set of repositories, with
`Metadata: Read` and `Actions: Read`. Do not supply write scopes.

## Secret boundary

Exactly one of `GITHUB_TOKEN` or `GITHUB_TOKEN_FILE` is read by the server
process in the personal profile. A token file must be a bounded, non-empty
regular file with owner-only permissions. The resolved token is attached only
to outbound requests to the configured GitHub API origin and must not appear in
logs, errors, metrics, fixtures, responses, browser assets, persisted data, or
screenshots. The browser communicates with Pipe Pulse's API and never receives
the token.

Environment variables are convenient for interactive use but expose the secret
to more process and shell surfaces. Prefer a permission-restricted token file
for unattended personal operation. Protect the process environment, local
`.env` file, container configuration, shell history, token file, backup, and
crash reports. Rotate the token immediately if exposure is suspected.

`PIPE_PULSE_GITHUB_API_URL` is trusted operator configuration. Pointing it to
an untrusted server can disclose the token. It must not be controllable by a
dashboard visitor. When a token is present, Pipe Pulse requires HTTPS except
for an explicit localhost or loopback test endpoint.

`PIPE_PULSE_GITHUB_WEB_URL` is likewise operator-controlled and must be an
HTTPS origin without credentials, query parameters, or a path. The server
publishes the resolved origin as `run_url_origin`; the UI renders outbound
workflow-run links only when their origin matches it exactly and their path is
a valid Actions run or attempt path.

## Metadata boundary

Even without source or logs, repository names, workflow names, commit
identities, timestamps, reliability statistics, and run URLs can reveal
confidential engineering activity. The dashboard API exposes this metadata to
any client that can reach it.

The application has no login, authorization policy, or tenant separation. Use
the demo profile for public demonstrations. Native personal mode is restricted
to loopback, and the demo-only Compose service publishes to host loopback. A
network-visible or shared personal deployment is unsupported; it requires a
separate authenticated-ingress threat model rather than an address override.

## Threats considered in the MVP

- Accidental token or authorization-header logging
- Over-scoped GitHub credentials
- Partial GitHub failures being mistaken for healthy zero values
- Untrusted repository/workflow text rendered as executable HTML
- Malformed timestamps or API values corrupting calculations
- Container privilege and writable-filesystem escalation

Repository and workflow values must be treated as untrusted text. The UI must
use safe text rendering and allow outbound links only to expected GitHub run
URLs. Partial collection failures remain visible as warnings.

## Out of scope for the MVP

- Internet-facing deployment without an external authentication layer
- Adversarial multi-tenancy
- Long-term encrypted storage, retention, and deletion controls
- GitHub webhook signature validation (the MVP does not receive webhooks)
- Automated workflow mutation or remediation
- Analysis of logs, artifacts, or repository contents

These are deployment or future-product boundaries, not claims that the risks
do not exist. Reassess the threat model before adding a database, webhooks,
GitHub App credentials, log ingestion, or hosted multi-user access.
