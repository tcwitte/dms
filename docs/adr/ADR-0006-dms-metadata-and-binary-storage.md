# ADR-0006: Metadata and binary storage

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS stores searchable document metadata and potentially large binary content.
The storage design must meet both needs while retaining the landing-zone
portability required by
[ADR-0001](../architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md).

## Considered Options

- Store metadata in MongoDB and binaries in S3-compatible object storage.
- Store both metadata and binaries in a single database.
- Bind binary storage to one provider's proprietary object API.

## Decision Outcome

Chosen option: store document metadata and revision records in MongoDB, and
store binary objects in an S3-compatible object store. The DMS deployment
configures the MongoDB URI and database separately from the S3 endpoint, bucket,
region, and credentials. A managed database or object store may be used only
when it preserves the application's standard interface: PostgreSQL or MongoDB
behavior for the database (see
[ADR-0003](../architecture-knowledge/adr/ADR-0003-open-source-databases.md))
and the S3-compatible operations used by DMS for object storage. Neither may
require proprietary extensions in application code.

The database and object store do not share a transaction. DMS writes immutable
objects before committing metadata and attempts to remove an orphan if the
metadata write fails. The pruning process removes objects before permanently
removing metadata, so failures retain metadata for retry.

**Inferred rationale:** keeping metadata and binary storage in systems suited to
their respective access patterns is consistent with the original DMS plan;
the separation also introduces cross-system failure cases that must be handled.

## Consequences

- Deployment configuration must provide both storage services and their
  credentials.
- Object keys and metadata references must stay consistent; cleanup and retry
  behavior is part of the application design.
- Operators must configure backups and retention for both systems.
