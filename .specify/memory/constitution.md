# DMS Constitution

## Core Principles

### I. Preserve landing-zone portability

Keep application architecture portable across landing zones, use Kubernetes
for application compute, and provide environment-specific integration through
configuration and standard interfaces. See
[architecture-knowledge ADR-0001](../../docs/architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md)
and
[architecture-knowledge ADR-0002](../../docs/architecture-knowledge/adr/ADR-0002-kubernetes-compute.md).

### II. Prefer standard database behavior and portable object storage

Prefer PostgreSQL or MongoDB behavior and allow managed services only when they
preserve the standard behavior the application uses. DMS stores metadata and
revision records in MongoDB and accesses object storage through a
provider-neutral port with compiled S3-compatible and Azure Blob adapters. See
[architecture-knowledge ADR-0003](../../docs/architecture-knowledge/adr/ADR-0003-open-source-databases.md)
and [DMS ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md);
ADR-0006 remains the historical record of the original storage choice.

### III. Default to Go and minimize dependencies

Use Go by default and add external dependencies only when they provide a
necessary capability; prefer the standard library when suitable. See
[architecture-knowledge ADR-0004](../../docs/architecture-knowledge/adr/ADR-0004-go-default-language.md)
and
[architecture-knowledge ADR-0005](../../docs/architecture-knowledge/adr/ADR-0005-minimize-dependencies.md).

### IV. Preserve DMS service contracts

Keep the HTTP API described in `openapi.yaml`; validate bearer tokens using the
configured OIDC issuer and audience; require ETag/If-Match preconditions for
updates and deletion; and preserve immutable revision and retry-safe pruning
behavior. See
[DMS ADR-0007](../../docs/adr/ADR-0007-openapi-http-api.md),
[DMS ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md),
[DMS ADR-0009](../../docs/adr/ADR-0009-optimistic-concurrency.md), and
[DMS ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).

## Additional Constraints

- DMS-specific architecture and service decisions are detailed in
  [`docs/adr`](../../docs/adr/README.md).
- Cross-application principles in
  [`docs/architecture-knowledge/adr`](../../docs/architecture-knowledge/adr/README.md)
  currently live in this repository as an interim arrangement; another
  repository must explicitly adopt them.
- The enterprise capability opportunity backlog is non-binding and is not an
  approved source of requirements.

## Development Workflow

- Keep each approved feature's SDD artifacts under `specs/<feature>/`.
- Use `spec.md` for user outcomes and acceptance criteria, `plan.md` for
  technical design, and `tasks.md` for implementation work.
- Cite applicable ADRs in feature artifacts. Check proposed specs and plans
  against this constitution and the relevant accepted ADRs before
  implementation.

## Governance

The constitution summarizes accepted choices; linked ADRs remain authoritative
for their decision scope, rationale, and history. A material new decision or a
change to an accepted decision requires a new or superseding ADR. Update
affected ADR indexes and this constitution together, and never silently use a
feature plan to amend an ADR.

Constitution versions use semantic versioning: increment MAJOR for incompatible
principle removals or redefinitions, MINOR for new principles or materially
expanded guidance, and PATCH for non-semantic clarification. Review each
feature's specification and plan for alignment with the constitution and
relevant ADRs; document and resolve any conflict through the ADR process.

**Version**: 1.1.0 | **Ratified**: 2026-12-29 | **Last Amended**: 2026-12-29
