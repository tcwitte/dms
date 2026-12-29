# Feature Specification: Document lifecycle and catalog

**Feature Branch**: Not reconstructed; the directory number is not evidence of a historical Git branch.
**Created**: 2026-12-29 (retrospective reconstruction date; not an original feature date)
**Status**: Retrospective baseline; describes current repository behavior, not a new feature proposal
**Input**: Original feature prompt unavailable; reconstructed from current source, OpenAPI, ADRs, tests, documentation, and available commit history.

> Story labels and ordering below are for traceability only. They do not
> reconstruct historical priorities, development sequence, or original
> acceptance criteria. The requirements describe the current baseline.

## User Scenarios & Testing

### User Story 1 - Create and retrieve a document (Priority: not reconstructed)

An API client creates a document by submitting its author, name, positive
retention duration, and initial non-empty binary. It can later retrieve the
active document's current metadata.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Submit a valid create request, then retrieve the
returned document ID and confirm that the response describes the document.
This is a present-day observable scenario, not a claim about a historical test.

**Acceptance Scenarios**:

1. **Given** valid required fields and a non-empty binary, **When** the client
   creates a document, **Then** the API returns `201`, a document ID,
   `Location`, and a quoted version ETag.
2. **Given** an active document ID, **When** the client gets that document,
   **Then** the API returns its current metadata and ETag.
3. **Given** a missing required value, non-positive retention duration, or
   empty binary, **When** the client creates a document, **Then** the request
   is rejected as invalid.

### User Story 2 - Change metadata and delete a document (Priority: not reconstructed)

A client updates one editable metadata field at a time or soft-deletes a
document using the current ETag.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Use a current ETag for a metadata update or delete, then
   check the returned metadata or normal-read visibility.

**Acceptance Scenarios**:

1. **Given** an active document and its current ETag, **When** the client
   updates exactly one of `author` or `name`, **Then** the updated metadata is
   returned.
2. **Given** an active document and its current ETag, **When** the client
   deletes it, **Then** the API returns `204` and the document is no longer
   available through ordinary reads or listings.
3. **Given** an unknown, deleted, or pruning document, **When** the client
   reads it, **Then** the API does not expose it as an active document.

### User Story 3 - Find and page through active documents (Priority: not reconstructed)

A client lists active documents with optional exact author/name filters,
creation/update time bounds, and limit/offset pagination.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Query the list endpoint with one or more documented
filters and pagination parameters; compare the response to matching active
documents.

**Acceptance Scenarios**:

1. **Given** optional author, name, and RFC3339 time bounds, **When** the
   client lists documents, **Then** matching active documents are returned.
2. **Given** omitted pagination values, **When** the client lists documents,
   **Then** the response uses the documented default limit and offset.
3. **Given** an invalid time bound or invalid limit, **When** the client lists
   documents, **Then** the request is rejected as invalid.

### Edge Cases

- Upload size is limited by `MAX_UPLOAD_BYTES` (32 MiB by default).
- Metadata updates accept exactly one JSON field (`author` or `name`) and
  reject multiple fields or trailing JSON.
- `limit=0` is rejected; the maximum limit is 100.
- Soft-deleted or actively pruned documents are excluded from normal reads and
  lists. Permanent pruning behavior is described in
  [004-retention-pruning](../004-retention-pruning/spec.md).
- Metadata changes create immutable revisions; revision and binary-history
  behavior is described in
  [002-binary-version-concurrency](../002-binary-version-concurrency/spec.md).

## Requirements

These are descriptive statements of the implemented baseline, not newly
approved scope.

### Functional Requirements

- **FR-001**: `POST /documents` accepts multipart `author`, `name`,
  `retention_days`, and `file`; required text values and the binary must be
  non-empty, retention days must be positive, and upload size is capped by
  `MAX_UPLOAD_BYTES` (32 MiB default).
- **FR-002**: `GET /documents/{id}` retrieves current metadata for an active
  document by ID.
- **FR-003**: `PUT /documents/{id}/metadata` updates exactly one of `author`
  or `name` per request.
- **FR-004**: `DELETE /documents/{id}` soft-deletes a document; ordinary reads
  and listings no longer expose it.
- **FR-005**: `GET /documents` supports exact `author` and `name` filters and
  inclusive RFC3339 `created_from`, `created_to`, `updated_from`, and
  `updated_to` bounds.
- **FR-006**: Listing defaults to `limit=50` and `offset=0`; the accepted
  limit range is 1–100.
- **FR-007**: Creation and metadata updates participate in the immutable
  revision and ETag behavior described in feature 002.

### Key Entities

- **Document**: Current author/name metadata, timestamps, retention days,
  binary upload time, version, media type, and size.
- **Filter**: Exact author/name values, creation/update time bounds, limit,
  and offset.

## Success Criteria

These criteria describe current observable outcomes; no historical product
metrics or targets were found.

### Measurable Outcomes

- **SC-001**: A valid creation request returns a document ID that can be used
  to retrieve the created active document.
- **SC-002**: A list response contains an `items` collection plus the effective
  `limit` and `offset`, and applies the supported filters.
- **SC-003**: After a successful soft delete, the document is absent from
  ordinary get and list results.

## Assumptions

- DMS is the HTTP API described by the checked-in OpenAPI contract; this
  reconstruction does not describe a separate user interface.
- Authentication applies as described in
  [003-oidc-shared-access](../003-oidc-shared-access/spec.md).
- Physical removal after soft deletion is asynchronous and belongs to feature
  004.
