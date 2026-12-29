# Implementation Plan: Binary history and optimistic concurrency

**Branch**: Not reconstructed (retrospective baseline)
**Date**: 2026-12-29 (reconstruction date, not original delivery date)
**Spec**: [spec.md](./spec.md)

## Summary

This plan maps the current revision and concurrency implementation. MongoDB
stores document metadata and revision snapshots; immutable binary objects use
S3-compatible storage. The current version is the optimistic concurrency
token surfaced as an HTTP ETag.

This retrospective snapshot records the S3-compatible implementation present
at reconstruction time. Feature
[006](../006-pluggable-object-storage/spec.md) moves provider code behind the
storage port; versioning and ETag behavior remain unchanged.

## Technical Context

**Language/Version**: Go 1.27.5 (`go.mod`)
**Primary Dependencies**: Go HTTP/JSON standard library, MongoDB driver, AWS SDK v2 S3 client
**Storage**: MongoDB revision metadata and S3-compatible immutable binary objects
**Testing**: Go tests cover revision snapshots, stale preconditions, and concurrent upload cleanup
**Target Platform**: DMS HTTP API; Kubernetes deployment is mapped in feature 005
**Project Type**: Backend HTTP API
**Performance Goals**: No measured latency or throughput target found.
**Constraints**: `If-Match` is a single quoted positive integer; metadata/binary updates and deletion require the current version.
**Scale/Scope**: No revision-count or document-count limit is specified by current evidence.

## Constitution Check

- The reconstructed storage choice follows DMS ADR-0006; ADR-0011 now
  supersedes its S3-only provider choice. MongoDB behavior remains aligned with
  architecture-knowledge ADR-0003.
- The OpenAPI-described version and ETag contract follows DMS ADR-0007.
- Optimistic concurrency follows DMS ADR-0009.
- Immutable revision and retention interaction follows DMS ADR-0010.
- No new architecture decision is proposed.

## Project Structure

```text
internal/dms/
├── http.go                    # Version endpoints and If-Match parsing
├── service.go                 # Revision creation and binary retrieval
├── mongo.go                   # Conditional metadata commit
└── types.go                   # Document, Version, ETag and BlobStore port
internal/blobstore/
└── s3.go                      # Current S3-compatible adapter
openapi.yaml                   # Version and precondition contract
```

**Structure Decision**: Current code centralizes revision orchestration in
`Service`, persists metadata/revision snapshots through `MongoRepository`, and
uses the provider-neutral `BlobStore` port. At baseline reconstruction time,
the S3 adapter was in `internal/dms/s3.go`; feature 006 moved it to
`internal/blobstore/s3.go` and added Azure Blob support.

## Complexity Tracking

No deviation from accepted ADRs is proposed or identified in this baseline.

## Evidence and Reconstruction Limits

- Contract: [openapi.yaml](../../openapi.yaml).
- Implementation: [service.go](../../internal/dms/service.go),
  [http.go](../../internal/dms/http.go),
  [mongo.go](../../internal/dms/mongo.go),
  [current S3 adapter](../../internal/blobstore/s3.go), and
  [current Azure adapter](../../internal/blobstore/azure.go).
- Tests: [service_test.go](../../internal/dms/service_test.go) includes
  `TestRevisionHistoryAndRetentionClock` and
  `TestConcurrentBinaryUploadsUseDistinctCleanupKeys`;
  [http_test.go](../../internal/dms/http_test.go) includes
  `TestIfMatchRequiresSingleStrongVersionETag`.
- Decisions: [ADR-0006](../../docs/adr/ADR-0006-dms-metadata-and-binary-storage.md),
  [current provider decision ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md),
  [ADR-0007](../../docs/adr/ADR-0007-openapi-http-api.md),
  [ADR-0009](../../docs/adr/ADR-0009-optimistic-concurrency.md), and
  [ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).
- Available source history records `bf12b62` (“Implement versioned DMS API”).
  It does not establish original story order or prompt.
