# ADR-0011: Pluggable object storage providers

**Status:** Accepted
**Date:** 2026-12-29
**Supersedes:** [ADR-0006](ADR-0006-dms-metadata-and-binary-storage.md) for
the object-storage provider decision

## Context and Problem Statement

DMS must remain portable across landing zones while supporting both
S3-compatible services and provider-native object storage. The existing
decision selects only an S3-compatible API, which excludes native Azure Blob
Storage. Kubernetes deployments also need to use workload identity and
platform credential chains rather than embedding long-lived credentials in
application configuration.

The existing immutable-object and retry-safe pruning design depends on a small
set of object operations: upload bytes with a content type, retrieve bytes and
content type, and delete an object idempotently. Those semantics must remain
independent of a provider SDK.

## Considered Options

- Keep S3 compatibility as the only supported interface.
- Replace S3 support with one provider-native object API.
- Keep a provider-neutral application port and supply compiled adapters for
  S3-compatible storage and Azure Blob Storage.
- Load provider implementations dynamically as Go plugins.

## Decision Outcome

Chosen option: DMS exposes a provider-neutral object-storage port and ships
S3-compatible and Azure Blob Storage adapters in the same compiled image.
`OBJECT_STORAGE_PROVIDER` selects the provider. If it is omitted, DMS retains
the legacy `s3` default for compatibility. An explicitly configured unknown
provider fails without falling back to another provider. Go runtime plugins
are not used.

The S3-compatible adapter supports AWS S3 and compatible endpoints, including
MinIO and STACKIT when configured with the provider's endpoint, bucket, region,
and credentials. STACKIT compatibility is an API-level expectation; live
STACKIT access has not been verified by this decision.

The Azure adapter uses Azure Blob Storage's native API. It uses Azure's
maintained Go SDK and default credential chain, which supports Kubernetes
workload identity where configured. A Kubernetes Secret may provide a
connection string as an explicit credential fallback, including for local
Azurite testing. The application does not silently switch providers or
credentials when configuration is invalid.

Both adapters preserve immutable object keys, content type on upload and
download, and idempotent deletion. Kubernetes chart configuration exposes
service-account and pod metadata controls for workload identity. MinIO
remains the default kind object-storage profile; Azurite is opt-in.

Provider selection applies to an installation's configured object store. This
decision does not provide automatic copying or migration of existing objects
between providers. Operators must retain access to the store that contains
existing objects or perform a separately planned migration.

## Dependency Rationale

The Azure identity and Blob SDKs add maintained dependencies, justified by
the requested native Azure integration and by avoiding hand-written identity
and storage protocols. This is a scoped exception consistent with
cross-application architecture-knowledge ADR-0005: minimize dependencies, but
do not reimplement complex security or wire-protocol behavior.

## Consequences

- Domain and service code depend only on the provider-neutral port.
- S3-compatible and Azure clients are constructed in provider adapters and
  selected by configuration shared by the API and prune command, with the
  legacy S3 default when provider selection is omitted.
- Deployments configure one provider per process. Existing S3 environment
  variable names remain supported for compatibility; new chart configuration
  uses provider-neutral names.
- Workload identity requires cloud-side identity and role/access assignments;
  chart metadata controls alone do not grant permissions.
- Local Azurite tests and the chart profile verify local Azure Blob semantics,
  not live Azure identity or account configuration.
- Operations remain storage-provider-specific; the application does not
  abstract bucket/container administration or cross-provider data migration.
