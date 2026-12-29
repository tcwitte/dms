# Implementation Plan: Document lifecycle and catalog

**Branch**: Not reconstructed (retrospective baseline)
**Date**: 2026-12-29 (reconstruction date, not original delivery date)
**Spec**: [spec.md](./spec.md)

## Summary

This is a map of the current DMS document/catalog implementation, not a
proposal or a recovered original plan. The Go HTTP API validates requests and
delegates lifecycle operations to a service backed by MongoDB metadata and
S3-compatible binary storage.

This retrospective snapshot records the S3-compatible implementation present
at reconstruction time. Feature
[006](../006-pluggable-object-storage/spec.md) adds the current provider
abstraction without changing the catalog behavior captured here.

## Technical Context

**Language/Version**: Go 1.27.5 (`go.mod`)
**Primary Dependencies**: Go HTTP/JSON standard library; MongoDB driver and AWS SDK-backed blob store
**Storage**: MongoDB document metadata; S3-compatible binary objects
**Testing**: Go package tests; current HTTP tests cover selected validation paths
**Target Platform**: HTTP service, packaged for Kubernetes by the Helm chart
**Project Type**: Backend HTTP API
**Performance Goals**: No measured throughput or latency goal found in repository evidence.
**Constraints**: Create requires non-empty author/name/binary and positive retention days; list defaults to 50 results and caps limit at 100.
**Scale/Scope**: No document-count or tenant-scale target found in repository evidence.

## Constitution Check

- **Landing-zone portability and Kubernetes compute**: consistent with
  architecture-knowledge ADR-0001/0002; deployment specifics are covered in
  feature 005.
- **Database and dependency choices**: MongoDB metadata and the reconstructed
  S3-compatible storage choice follow architecture-knowledge ADR-0003 and DMS
  ADR-0006. ADR-0011 now supersedes the S3-only provider choice.
- **API contract**: OpenAPI synchronization follows DMS ADR-0007.
- **Lifecycle and deletion**: soft delete and subsequent pruning follow DMS
  ADR-0010; ETag preconditions are detailed in DMS ADR-0009 and feature 002.
- No new architecture decision is proposed by this retrospective document.

## Project Structure

```text
internal/dms/
├── http.go          # Routes, request parsing, responses
├── service.go       # Create, get, update, list and delete operations
├── mongo.go         # Metadata repository and filtering
└── types.go         # Document, Filter, repository and BlobStore contracts
internal/blobstore/
├── s3.go            # Current S3-compatible adapter
└── azure.go         # Current Azure Blob adapter
openapi.yaml         # Public HTTP contract
```

**Structure Decision**: At reconstruction time the DMS package held the HTTP,
service, repository, and S3 adapter responsibilities. Feature 006 moves
provider implementations to `internal/blobstore`; service logic continues to
depend only on the provider-neutral port.

## Complexity Tracking

No deviation from the constitution is proposed. No additional architectural
complexity is being introduced.

## Evidence and Reconstruction Limits

- Contract: [openapi.yaml](../../openapi.yaml).
- Implementation: [http.go](../../internal/dms/http.go),
  [service.go](../../internal/dms/service.go),
  [mongo.go](../../internal/dms/mongo.go), and
  [types.go](../../internal/dms/types.go).
- Existing test evidence: [http_test.go](../../internal/dms/http_test.go)
  and [service_test.go](../../internal/dms/service_test.go).
- Decision references: [DMS ADR index](../../docs/adr/README.md),
  [ADR-0007](../../docs/adr/ADR-0007-openapi-http-api.md),
  [ADR-0009](../../docs/adr/ADR-0009-optimistic-concurrency.md), and
  [ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).
- Available source history records `bf12b62` (“Implement versioned DMS API”).
  It does not recover the original prompt, user-story priorities, or feature
  development sequence.
- Current tests exercise soft deletion and selected HTTP validation, but do
  not provide dedicated coverage for every creation, get, filter, and
  pagination contract. See `tasks.md`; no missing test is represented as a
  historical task.
