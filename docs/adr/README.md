# DMS Architecture Decision Records

This directory records accepted architecture decisions specific to DMS.
Records use the [MADR](https://adr.github.io/madr/) format. Accepted records
describe current guidance; a later decision that changes one should supersede
it rather than silently rewriting history.

These records were reconstructed from approved DMS plans and the implementation
in the repository. The decisions state the approved choices; any rationale
identified as inferred is a reasoned explanation, not a verbatim user decision.
The date on each record is when it was written down here, not necessarily when
the choice was first made.

## Applicable cross-application principles

The principles in
[`docs/architecture-knowledge/adr`](../architecture-knowledge/adr/README.md)
apply across applications. They are kept in this repository temporarily;
their presence here does not automatically make them available to, or adopted
by, other repositories.

For a diagrammed overview of the DMS runtime and configurable landing-zone
options, see the [DMS architecture overview](../architecture/dms-overview.md).

## DMS decisions

| ADR | Decision |
|---|---|
| [ADR-0006: Metadata and binary storage](ADR-0006-dms-metadata-and-binary-storage.md) | Store metadata in MongoDB and binaries separately; its S3-only provider choice is superseded by ADR-0011. |
| [ADR-0007: OpenAPI-described HTTP API](ADR-0007-openapi-http-api.md) | Expose the service through an HTTP API documented in OpenAPI. |
| [ADR-0008: OIDC authentication](ADR-0008-oidc-authentication.md) | Validate bearer tokens with the configured OIDC issuer and audience. |
| [ADR-0009: Optimistic concurrency](ADR-0009-optimistic-concurrency.md) | Protect updates and deletion with ETag/If-Match preconditions. |
| [ADR-0010: Immutable revisions and retention](ADR-0010-immutable-revisions-and-retention.md) | Keep immutable revisions and prune expired or soft-deleted documents with retry-safe processing. |
| [ADR-0011: Pluggable object storage providers](ADR-0011-pluggable-object-storage-providers.md) | Use compiled provider adapters for S3-compatible services and native Azure Blob Storage. |

Identifiers remain globally sequential across both ADR collections to preserve
existing references and history.
