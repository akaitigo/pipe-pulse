# Security policy

## Supported versions

Pipe Pulse is pre-1.0 software. Security fixes are applied to the latest commit
on `main`; older snapshots and forks are not maintained by this repository.

## Reporting a vulnerability

Please do not open a public issue for a suspected vulnerability. Use GitHub's
**Report a vulnerability** flow on the repository Security tab to create a
private security advisory. Include:

- A concise description and likely impact
- Reproduction steps or a minimal proof of concept
- The affected commit and deployment mode
- Whether a GitHub token or private metadata may have been exposed
- Any mitigation you have already tested

If private vulnerability reporting is unavailable, contact the repository
owner privately through the contact method listed on their GitHub profile and
ask for a secure reporting channel. Do not include secrets in the initial
message.

You should receive acknowledgement within seven days. Timing for validation,
fixes, and disclosure depends on severity and whether credentials must be
revoked. Please rotate any token you believe was exposed rather than waiting
for the investigation.

## Operational precautions

- Give Pipe Pulse only `Metadata: Read` and `Actions: Read` access to the
  repositories being inspected.
- Use the fixture-only demo profile for public demonstrations.
- Keep the personal profile on loopback. Network-visible or shared deployment
  is unsupported without a separate authenticated-ingress threat model.
- Treat dashboard output as potentially sensitive engineering metadata.
- Never put a real token in `.env.example`, an issue, test fixture, screenshot,
  or workflow log.

See [Security and privacy boundaries](docs/security-and-privacy.md) for the
MVP threat model and explicit non-goals.
