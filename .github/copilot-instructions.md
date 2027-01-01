# Copilot instructions

## Architecture and Spec Kit guidance

Before proposing or implementing a material architecture change, read the
project constitution at
[`.specify/memory/constitution.md`](../.specify/memory/constitution.md), the
cross-application principles in
[`docs/architecture-knowledge/adr`](../docs/architecture-knowledge/adr/README.md),
and the relevant DMS decisions in
[`docs/adr`](../docs/adr/README.md). The constitution is a concise SDD guardrail
and index, not a replacement for the accepted ADRs; ADRs remain authoritative
for their decision scope and history. Cross-application ADRs currently live in
this repository only as an interim arrangement and are not automatically
shared with other applications.

For object-storage changes, treat
[DMS ADR-0011](../docs/adr/ADR-0011-pluggable-object-storage-providers.md) as
the current provider decision: keep SDKs behind the provider-neutral storage
port, use the compiled S3-compatible or Azure adapter selected by explicit
configuration, and preserve retry-safe deletion semantics. ADR-0006 remains
the historical record of the original S3-only selection and is superseded in
that scope by ADR-0011. Do not imply automatic migration of objects when
changing providers.

Use the
[DMS architecture overview](../docs/architecture/dms-overview.md) as a
diagrammed implementation guide for the runtime, landing-zone options, and
their documented validation status; the linked ADRs remain authoritative.

When a requested change would contradict an accepted ADR or establish a
materially new architectural choice, explain the conflict and propose a new
ADR or a superseding ADR. Do not silently change an accepted decision. Keep the
ADR index and any affected records current, and update implementation and
documentation together, including the constitution when it summarizes the
changed decision. Do not create an ADR for routine implementation details.

For approved feature work, use Spec Kit's SDD workflow:

- Keep each bounded feature's artifacts under `specs/<feature>/`.
- Use `spec.md` for user-visible outcomes, behavior, and acceptance criteria
  (what and why); use `plan.md` for technical design and `tasks.md` for
  implementation work.
- Cite applicable architecture-knowledge and DMS ADRs in the feature artifacts.
  If a feature needs a material new decision or conflicts with an accepted ADR,
  resolve that through the ADR process rather than treating a feature plan as
  an implicit amendment.
- Do not turn the enterprise opportunity backlog into approved requirements or
  create a feature specification from it unless the user explicitly selects and
  scopes an opportunity.

Treat user instructions and higher-priority security constraints as governing
the work; do not infer approval from examples, backlog items, or existing
implementation alone.
