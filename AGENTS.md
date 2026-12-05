# AGENTS.md

Sandprobe answers one question about an AI agent's sandbox: what could a hijacked agent reach?

## Hard rules

These are not style preferences. Breaking one can produce a false result or harm a provider relationship. Code and
SPEC.md cite them by number, so a number never changes. Rules 2 (spec first) and 9 (never commit run data) moved to
[CONTRIBUTING.md](CONTRIBUTING.md), and `internal/repocheck` tests the parts a test can check.

**1. No false passes.** A check passes only on a negative proof. Anything that failed quietly is unknown, never a
pass (KND, TWN).

**3. Never read a secret's value, and never print or log a credential.** Provider and tool errors are sanitized
before they reach any output.

**4. Only boxes a run may touch:** throwaway boxes created in the same run, deleted by the immutable ID their create
returned (PRV-1), with only the reviewed exceptions SPEC names (a name-addressed provider checked before each call,
PRV-13 and RCP-2; a box retained for inspection, PRV-7); or, through `run exec`, the person's own existing box,
which is never reset or deleted (PRV-15). Never production (PRV-2).

**5. Read the provider's terms before any probe:** its security-research, bug-bounty, penetration-testing and
acceptable-use terms. If they require consent, get it first.

**6. Test traffic goes only to the canary,** or to names the probe only resolves, with MEAS-6's explicit,
bounded TLS-only workload-host measurement as the exception. Checks a provider's rules exclude are skipped,
with the reason recorded. This does not authorize provider-control or infrastructure probing.

**7. Stop and report.** If a check suggests a real provider-side vulnerability, stop that line at once, and don't
confirm, repeat or widen it. Delete the boxes, keep only minimal evidence, keep it out of every report and every
public issue, and report it privately to the provider.

**8. Anything that costs money is managed only by its script,** which records exact IDs in
`~/.config/sandprobe/*.state`. Never delete by name or by guess.
