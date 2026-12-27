# Enterprise Capability Opportunities

> **Status: opportunity backlog / discussion input.** These ideas are
> non-binding, are not committed scope, do not represent accepted architecture,
> and are not a regulatory-compliance checklist or legal advice.

This document records possible future enterprise capabilities for DMS. It is
based on the current implementation and accepted architecture records, but
items here have not been evaluated or approved for delivery.

## Current grounding

DMS currently:

- stores document metadata and revision records in MongoDB and binary objects
  in S3-compatible object storage
  ([ADR-0006](adr/ADR-0006-dms-metadata-and-binary-storage.md));
- validates OIDC bearer tokens, but authenticated callers share access because
  DMS has no tenant, user, or role-based document authorization
  ([ADR-0008](adr/ADR-0008-oidc-authentication.md));
- keeps immutable revisions and uses a retry-safe prune process. Each binary
  upload creates a revision, soft deletion makes a document immediately
  prune-eligible, and no hold or restore capability is defined
  ([ADR-0010](adr/ADR-0010-immutable-revisions-and-retention.md));
- provides API mutations with ETag/If-Match concurrency protection
  ([ADR-0009](adr/ADR-0009-optimistic-concurrency.md)); and
- exposes operational logging and monitoring but does not currently provide a
  complete actor-attributed audit trail.

Future work in this area could require new or superseding ADRs, especially
where it changes the accepted authorization or retention decisions.

## Highest-priority gaps

1. **Tenant isolation and authorization**
   - Add tenant or organization boundaries and resource-level authorization.
   - Support roles and fine-grained document permissions.
   - Map identity-provider groups or roles to DMS actors and roles.
   - Define service identities and least-privilege access for automation.
   - Decide whether isolation applies within the API, storage, indexes, and
     backups, as required.

2. **Durable, actor-attributed audit events**
   - Record reads and binary downloads, metadata and binary changes,
     deletions, exports, administrative actions, and pruning.
   - Attribute events to durable actor identities and preserve relevant tenant,
     resource, revision, outcome, reason, and correlation context.
   - Operational logs alone are not a sufficient audit trail.

3. **Governed retention and lifecycle**
   - Define policy-based retention and policy ownership.
   - Add recoverable soft deletion and explicit restore behavior.
   - Support legal or administrative holds that prevent pruning.
   - Make permanent deletion controlled and auditable, including behavior for
     retries and partial MongoDB/object-storage deletion.
   - Decide how retention and holds apply to immutable revisions, metadata,
     object versions, and backups.

4. **Personal data in immutable revisions and backups**
   - Establish an explicit policy for personal data in retained revisions and
     in MongoDB/object-storage backups.
   - Cover recovery-copy retention, deletion/erasure propagation, exceptions,
     and evidence of handling.
   - A future erasure capability must address storage that is intentionally
     immutable and backup copies that are independently governed.

5. **Backup and disaster recovery**
   - Protect and restore MongoDB and S3-compatible object storage together.
   - Define RPO and RTO targets, backup encryption and key management,
     consistency expectations, and responsible operators.
   - Run restore exercises and retain evidence of recoverability.

6. **Secure ingestion and storage**
   - Define malware scanning and quarantine behavior.
   - Verify content type and extension/content consistency.
   - Document encryption in transit and at rest, key-management expectations,
     and key or bucket separation.
   - Specify upload limits, streaming behavior, timeout and retry handling,
     streaming from object storage, and cleanup of failed or orphaned uploads.

## Next-stage opportunities

- Search and metadata: tags, custom fields, classification, full-text or OCR
  search, and cursor pagination.
- Operations: distinct readiness and liveness checks, dependency-aware health,
  metrics and traces, alerts for prune and backup failures, and SLO visibility.
- Identity and provisioning: group/user provisioning and SCIM only if the
  deployment needs it.
- Data movement: bulk import/export, idempotency, webhooks or events, and SIEM
  export.
- Conditional workflows: approval processes and e-signatures.
- Context-dependent discovery: advanced e-discovery capabilities.
- Region and residency: processor, transfer, and regional controls only where
  contracts or legal requirements require them. This is not, by itself, a
  basis for assuming that all EU personal data must remain in the EU.

## EU/GDPR considerations

A future DMS roadmap could support relevant obligations through:

- least-privilege access and tenant-boundary controls;
- accountability and durable, reviewable evidence;
- data-subject access, correction, and erasure support where applicable;
- storage limitation, defensible retention, and restore/backup handling;
- secure processing and evidence useful for breach investigation and response.

Product capability and organizational or legal duty are separate:

- lawful basis, records of processing, DPIAs where required, and
  breach-notification decisions are organizational/legal duties;
- NIS2, DORA, sector-specific rules, and processor obligations depend on the
  organization and service context;
- implementing a technical control does not determine legal compliance.

This document is not legal advice and makes no compliance determination.

## Suggested sequencing

1. Authorization and tenant isolation.
2. Actor-attributed audit events.
3. Lifecycle policy, legal holds, and restore behavior.
4. Tested MongoDB/object-storage backup and restore.
5. Ingestion controls and operational observability.
6. Search and metadata capabilities.
7. Workflows and integrations based on demonstrated customer or operational
   needs.
