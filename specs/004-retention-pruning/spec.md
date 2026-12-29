# Feature Specification: Retention and retry-safe pruning

**Feature Branch**: Not reconstructed; the directory number is not evidence of a historical Git branch.
**Created**: 2026-12-29 (retrospective reconstruction date; not an original feature date)
**Status**: Retrospective baseline; describes current repository behavior, not a new feature proposal
**Input**: Original feature prompt unavailable; reconstructed from current source, OpenAPI, ADRs, tests, documentation, and available commit history.

> Story labels and ordering are traceability labels only. No historical
> prioritization, sequence, or original acceptance criteria is inferred.
> This retrospective baseline records the S3-compatible deployment present
> when reconstructed. Feature
> [006](../006-pluggable-object-storage/spec.md) extends the same pruning
> operations to Azure Blob; it does not change the retention rules described
> here.

## User Scenarios & Testing

### User Story 1 - Retain revisions for the configured interval (Priority: not reconstructed)

A document remains available while its latest binary upload is within its
configured retention interval. A metadata-only update does not restart that
interval.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Advance the service clock across the retention boundary
and check whether pruning selects the document.

**Acceptance Scenarios**:

1. **Given** an active document before its binary retention expiry, **When**
   the prune operation runs, **Then** it is not selected for permanent removal.
2. **Given** a metadata update, **When** the retention timestamp is inspected,
   **Then** the existing binary upload time remains unchanged.
3. **Given** a replacement binary, **When** the new revision is stored,
   **Then** its upload time starts the document's current retention interval.

### User Story 2 - Soft-delete and eventually remove eligible documents (Priority: not reconstructed)

A client soft-deletes an active document; an operator or scheduled job later
prunes it and its stored binaries.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Soft-delete a document and run the prune service;
confirm that it is hidden immediately and eventually removed.

**Acceptance Scenarios**:

1. **Given** an active document, **When** it is soft-deleted, **Then** it is
   immediately hidden and eligible for pruning without waiting for retention.
2. **Given** an eligible document, **When** pruning succeeds, **Then** its
   revision binaries are deleted before its metadata record.
3. **Given** a partial object-store deletion failure, **When** pruning returns
   an error, **Then** the document stays hidden and a later prune can retry.

### User Story 3 - Recover safely from expired workers (Priority: not reconstructed)

A new worker may claim eligible work after an earlier worker lease expires,
without allowing the stale worker to delete under the newer claim.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Expire a claim, claim again, and verify that the old
claim token cannot perform the final metadata deletion.

**Acceptance Scenarios**:

1. **Given** an active prune claim, **When** its lease expires, **Then** the
   document remains hidden from ordinary reads and lists.
2. **Given** a new worker replaces an expired claim, **When** the old worker
   attempts to delete metadata with its prior token, **Then** the operation is
   rejected.

### Edge Cases

- The retention clock is based on the latest binary upload, not metadata
  updates.
- A soft delete makes the document prune-eligible immediately.
- MongoDB and S3-compatible object storage do not share a transaction; partial
  deletion must remain retryable and must not restore visibility.
- The current evidence does not establish any retention controls beyond the
  implemented expiry, soft delete, and prune flow.

## Requirements

These are descriptive statements of the implemented baseline, not newly
approved scope.

### Functional Requirements

- **FR-001**: Creation requires a positive `retention_days` value.
- **FR-002**: Binary upload time plus the configured retention days determines
  expiry; metadata updates do not reset that timestamp, while new binary
  uploads do.
- **FR-003**: API deletion is soft deletion and makes the document immediately
  prune-eligible.
- **FR-004**: Pruning claims eligible documents, hides claimed documents from
  normal reads/lists, deletes revision objects, then conditionally deletes
  metadata.
- **FR-005**: A failed or partial prune remains hidden and can be retried.
- **FR-006**: Expired claims can be replaced; claim tokens fence stale workers
  from deleting metadata under a newer claim.
- **FR-007**: A prune claim has a 30-minute lease in the current repository
  implementation.
- **FR-008**: Operators can invoke the `dms prune` command; the Helm chart
  schedules it as a Kubernetes CronJob (deployment details in feature 005).

### Key Entities

- **Retention interval**: Configured positive day count measured from the
  latest binary upload.
- **Prune claim**: Temporary lease plus token controlling work on an eligible
  document.
- **Prune candidate**: Expired or soft-deleted document available to be
  claimed.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A document inside its retention period remains stored after a
  prune run.
- **SC-002**: An eligible document is removed only after its binary objects
  have been deleted successfully.
- **SC-003**: A document remains hidden during a partial failure and after
  lease expiry until a valid worker completes pruning.
- **SC-004**: A stale claim token cannot delete metadata under a newer claim.

No historical prune-latency, retention-policy, or operational SLO target was
found.

## Assumptions

- Pruning is asynchronous; an eligible record may remain stored until a
  scheduled or operator-started run succeeds.
- This baseline describes the existing retention behavior only. It does not
  infer additional retention policies from the opportunity backlog.
- Immutable revision details are described in
  [002-binary-version-concurrency](../002-binary-version-concurrency/spec.md).
