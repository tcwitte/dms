# Architecture Decision Records

This directory records DMS-wide architecture principles and decisions. Records
use the [MADR](https://adr.github.io/madr/) format and are numbered in order.
Accepted records describe current guidance; a later decision that changes one
should supersede it rather than silently rewriting history.

These records were reconstructed from approved DMS plans and the implementation
in the repository. The decisions state the approved choices; any rationale
identified as inferred is a reasoned explanation, not a verbatim user decision.
The date on each record is when it was written down here, not necessarily when
the choice was first made.

## Principles

| ADR | Decision |
|---|---|
| [ADR-0001: Landing-zone neutrality](ADR-0001-landing-zone-neutrality.md) | Keep application architecture portable across landing zones. |
| [ADR-0002: Kubernetes for compute](ADR-0002-kubernetes-compute.md) | Use Kubernetes as the application compute platform. |
| [ADR-0003: Open-source database software](ADR-0003-open-source-databases.md) | Prefer standard PostgreSQL or MongoDB behavior; compatible managed services are allowed. |
| [ADR-0004: Go as the default language](ADR-0004-go-default-language.md) | Use Go by default, with documented exceptions. |
| [ADR-0005: Minimize dependencies](ADR-0005-minimize-dependencies.md) | Keep dependencies to the minimum needed to reduce supply-chain risk. |

## DMS decisions

| ADR | Decision |
|---|---|
| [ADR-0006: Metadata and binary storage](ADR-0006-dms-metadata-and-binary-storage.md) | Store metadata in MongoDB and binaries in S3-compatible object storage. |
| [ADR-0007: OpenAPI-described HTTP API](ADR-0007-openapi-http-api.md) | Expose the service through an HTTP API documented in OpenAPI. |
| [ADR-0008: OIDC authentication](ADR-0008-oidc-authentication.md) | Validate bearer tokens with the configured OIDC issuer and audience. |
| [ADR-0009: Optimistic concurrency](ADR-0009-optimistic-concurrency.md) | Protect updates and deletion with ETag/If-Match preconditions. |
| [ADR-0010: Immutable revisions and retention](ADR-0010-immutable-revisions-and-retention.md) | Keep immutable revisions and prune expired or soft-deleted documents with retry-safe processing. |
