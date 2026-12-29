# Implementation Plan: Retention and retry-safe pruning

**Branch**: Not reconstructed (retrospective baseline)
**Date**: 2026-12-29 (reconstruction date, not original delivery date)
**Spec**: [spec.md](./spec.md)

## Summary

The current service computes expiry from `binary_uploaded_at` plus
`retention_days`, considers soft-deleted documents immediately eligible, and
uses MongoDB claims/tokens with a 30-minute lease to coordinate pruning. It
removes S3-compatible objects before deleting metadata, and leaves incomplete
work hidden for retry.
The `dms prune` command is scheduled by the deployment CronJob described in
feature 005.

This retrospective snapshot describes the S3-compatible adapter present at
reconstruction time. Feature
[006](../006-pluggable-object-storage/spec.md) extends the provider boundary
to Azure Blob while preserving the claim, object-delete, and retry sequence.

## Technical Context

**Language/Version**: Go 1.27.5 (`go.mod`)
**Primary Dependencies**: Go standard library, MongoDB driver, AWS SDK v2 S3 client
**Storage**: MongoDB claims and metadata; S3-compatible objects for each revision
**Testing**: Go service tests cover expiry, partial failures, retries, lease expiry, and token fencing; MongoDB integration test is environment-gated.
**Target Platform**: `dms prune` operator command and Kubernetes CronJob
**Project Type**: Backend service/maintenance command
**Performance Goals**: No prune throughput or completion-time SLO found.
**Constraints**: Objects are deleted before metadata; a claim remains effective until successful removal; stale claim tokens cannot complete a newer claim.
**Scale/Scope**: No candidate-volume or retention-period maximum is documented.

## Constitution Check

- The reconstructed MongoDB/S3 separation follows DMS ADR-0006; ADR-0011 now
  supersedes its S3-only provider choice.
- Immutable revisions, retention, and retry-safe pruning follow DMS ADR-0010.
- Kubernetes scheduling follows architecture-knowledge ADR-0002.
- No additional retention policy or architecture decision is inferred.

## Project Structure

```text
cmd/dms/main.go                           # dms prune command
internal/dms/service.go                   # Candidate orchestration and object deletion
internal/dms/mongo.go                     # Eligibility, claim lease/token, fenced removal
internal/dms/service_test.go              # In-memory failure/retry/fencing tests
internal/dms/mongo_integration_test.go    # Optional live MongoDB fencing test
charts/dms/templates/cronjob.yaml         # Scheduled invocation
```

**Structure Decision**: Prune orchestration is a service method backed by a
MongoDB repository and a blob-store interface. Kubernetes provides the default
schedule; no API route starts pruning.

## Complexity Tracking

No deviation from accepted decisions is proposed. The cross-system retry logic
is part of the existing MongoDB/object-store design, not new complexity from
this reconstruction.

## Evidence and Reconstruction Limits

- Implementation: [service.go](../../internal/dms/service.go),
  [mongo.go](../../internal/dms/mongo.go), and
  [cmd/dms/main.go](../../cmd/dms/main.go).
- Tests: [service_test.go](../../internal/dms/service_test.go) includes
  `TestPruneDeletesObjectsAndMetadata`,
  `TestPartialPruneKeepsDocumentHiddenUntilRetryCompletes`,
  `TestPruneTokenKeepsDocumentHiddenAfterLeaseExpiry`, and
  `TestExpiredPruneWorkerCannotReleaseOrDeleteNewClaim`.
- [mongo_integration_test.go](../../internal/dms/mongo_integration_test.go)
  contains a live MongoDB lease/fencing test gated by `MONGO_TEST_URI`. It was
  skipped in the current test run because that variable was not configured.
- Decisions: [ADR-0006](../../docs/adr/ADR-0006-dms-metadata-and-binary-storage.md),
  [current provider decision ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md)
  and [ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).
- Available source history places the service in `bf12b62` (“Implement
  versioned DMS API”) and the CronJob in `bf06cbe` (“Add kind Kubernetes
  deployment”). These commit identifiers do not establish original user
  priorities or an original feature sequence.
