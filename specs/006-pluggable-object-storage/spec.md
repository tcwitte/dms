# Feature Specification: Pluggable object storage providers

**Feature Branch**: `tcwitte-adopt-spec-kit-in-dms` (current branch; feature
directory uses sequential identifier 006)
**Created**: 2026-12-29
**Status**: Approved
**Input**: User request to abstract object storage and support S3-compatible and native Azure Blob providers, with Kubernetes-friendly identity and an opt-in Azurite profile.

## User Scenarios & Testing

### User Story 1 - Select an S3-compatible object store (Priority: P1)

An operator configures DMS to use AWS S3 or an S3-compatible endpoint such as
MinIO or STACKIT. The same DMS image keeps using the existing immutable object
keys and service behavior.

**Why this priority**: This preserves the currently deployed storage path
while making endpoint and credentials deployment-specific.

**Independent Test**: Unit/configuration tests verify provider selection,
endpoint, region, path-style mode, and legacy S3 environment compatibility;
an opt-in endpoint test verifies byte, content-type, and delete semantics.

**Acceptance Scenarios**:

1. **Given** provider `s3` and valid bucket/region configuration, **When**
   DMS starts, **Then** API and prune use the S3-compatible adapter.
2. **Given** a compatible endpoint and valid credentials, **When** an object
   is uploaded, fetched, and deleted, **Then** bytes and content type are
   preserved and repeated deletion succeeds.
3. **Given** existing `S3_ENDPOINT` and `S3_BUCKET` configuration without an
   explicit provider, **When** DMS starts, **Then** the S3-compatible adapter
   remains selected for backward compatibility.

### User Story 2 - Use native Azure Blob Storage (Priority: P1)

An operator selects Azure Blob Storage for API and prune using the same DMS
image, with Azure's default credential chain and a Kubernetes Secret
connection-string fallback when explicitly configured.

**Why this priority**: Native Azure Blob support allows DMS to run in Azure
without requiring an S3 compatibility layer.

**Independent Test**: Configuration tests verify credential source selection
and failures; an opt-in Azurite test verifies upload, retrieval, content type,
and idempotent deletion without requiring live Azure credentials.

**Acceptance Scenarios**:

1. **Given** provider `azure`, an account URL, and an available Azure
   credential, **When** API or prune starts, **Then** the Azure adapter is
   constructed using the default Azure credential chain.
2. **Given** a Kubernetes workload identity configured for the service
   account and pod, **When** Azure credentials are resolved, **Then** DMS uses
   that identity without a committed or Helm-embedded secret.
3. **Given** a configured Azure connection string from a Kubernetes Secret,
   **When** Azure adapter construction is requested, **Then** that explicit
   connection-string credential is used.
4. **Given** unknown provider or incomplete Azure configuration, **When** DMS
   starts, **Then** it returns a clear error rather than silently selecting or
   falling back to another provider.

### User Story 3 - Configure provider identity in Kubernetes (Priority: P1)

An operator configures provider, storage location, credentials Secret
references, service-account metadata, and pod labels/annotations in Helm.
MinIO remains the default kind profile; an opt-in profile runs Azurite.

**Why this priority**: Provider portability must work through Kubernetes
configuration and identity conventions, not just local code.

**Independent Test**: Helm lint and render checks verify provider-specific
environment and Secret references, service-account selection, pod metadata,
MinIO defaults, and the optional Azurite resources.

**Acceptance Scenarios**:

1. **Given** the default kind profile, **When** rendered, **Then** it keeps
   MinIO and selects the S3-compatible provider.
2. **Given** Azure provider values, **When** rendered, **Then** API and prune
   receive matching provider configuration and service-account settings.
3. **Given** the Azurite profile, **When** rendered, **Then** it enables the
   local Azure-compatible endpoint without enabling MinIO.
4. **Given** an external production profile, **When** rendered, **Then**
   secrets remain references to pre-created Kubernetes Secrets and no secret
   value is embedded in the chart.

## Edge Cases

- Missing provider-specific settings and an unknown provider fail clearly
  during application startup.
- Azure deletion of an already absent object is treated as success so prune
  can safely retry after partial failure.
- Azure download returns the stored content type, with the same fallback to
  `application/octet-stream` used by the S3 adapter when none is present.
- Cloud workload identity configuration requires corresponding cloud-side
  role/access assignments; Helm metadata cannot create those permissions.
- Selecting a different provider does not migrate objects already stored in
  another provider. Existing object references require access to their
  original store unless a separate migration is performed.
- STACKIT is expected to work through its S3-compatible endpoint and
  credentials; live STACKIT access is not a required CI dependency.

## Requirements

### Functional Requirements

- **FR-001**: DMS MUST expose one provider-neutral object-storage contract for
  upload, download, and deletion, without provider SDK types in service/domain
  code.
- **FR-002**: The compiled DMS image MUST include an S3-compatible adapter and
  a native Azure Blob adapter, selected by explicit provider configuration.
- **FR-003**: The S3-compatible adapter MUST accept endpoint, bucket, region,
  addressing mode, and the AWS SDK credential chain, including S3-compatible
  endpoints such as MinIO and STACKIT.
- **FR-004**: The Azure adapter MUST support Azure's default credential chain,
  including workload identity where configured, and an explicitly configured
  connection string from a Secret.
- **FR-005**: Both adapters MUST preserve object keys, bytes, and media types,
  and deletion MUST be safe to repeat for pruning retries.
- **FR-006**: API and prune MUST use the same provider factory and
  configuration. Unknown or invalid provider configuration MUST return an
  actionable error and MUST NOT silently fall back.
- **FR-007**: Existing S3 environment variables MUST remain supported when
  the provider selection is omitted; new Helm configuration MUST use
  provider-neutral storage settings.
- **FR-008**: Helm MUST expose service-account creation/name/annotations and
  API/prune pod labels/annotations for Kubernetes workload identity.
- **FR-009**: The default kind profile MUST retain MinIO. An opt-in Azurite
  profile and environment-gated integration test MUST exercise Azure Blob
  operations without requiring live Azure credentials in CI.
- **FR-010**: Chart configuration MUST reference external Secret keys for
  provider credentials and MUST NOT embed production secrets.
- **FR-011**: Documentation MUST state that changing providers does not
  automatically migrate existing objects.

### Key Entities

- **Object storage port**: Application-facing upload, download, and delete
  operations used by revisions and pruning.
- **Provider adapter**: A compiled implementation of that port for S3
  compatibility or native Azure Blob.
- **Storage configuration**: Explicit provider, endpoint/account, bucket or
  container, region, addressing options, and credential references.
- **Workload identity configuration**: Kubernetes service-account and pod
  metadata used by a cluster identity integration.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Both configured providers pass tests for upload, download,
  content-type preservation, and idempotent deletion; Azure's local semantic
  test runs against Azurite when opted in.
- **SC-002**: API and prune resolve the same configured adapter; invalid
  provider names fail with an explicit error.
- **SC-003**: Helm lint and rendering pass for default, kind, production,
  Azure workload identity, and opt-in Azurite profiles.
- **SC-004**: Rendered Azure workloads carry configured service-account and
  pod metadata, and external credential values appear only as Secret
  references.
- **SC-005**: Existing kind configuration continues to select MinIO and
  preserves current local developer startup instructions.

## Assumptions

- Each running DMS installation uses one configured provider.
- S3 compatibility is the interoperability contract for AWS S3, MinIO, and
  STACKIT; no provider-specific live service is available for this
  implementation's verification.
- Azure's supported Go SDK credential chain is the normal identity path;
  connection strings are an explicit fallback for Secret-backed deployments
  and local Azurite only.
- Azure containers and S3 buckets are provisioned outside the application.
- Automatic cross-provider migration is out of scope.

## Architecture Decisions

- This feature implements
  [DMS ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md),
  which supersedes the object-provider choice in
  [DMS ADR-0006](../../docs/adr/ADR-0006-dms-metadata-and-binary-storage.md).
- Azure SDK dependencies are justified by the native Azure API and credential
  chain; see architecture-knowledge
  [ADR-0005](../../docs/architecture-knowledge/adr/ADR-0005-minimize-dependencies.md).
- Provider selection does not alter immutable revision or retry-safe prune
  behavior documented in
  [DMS ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).
