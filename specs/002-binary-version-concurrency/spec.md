# Feature Specification: Binary history and optimistic concurrency

**Feature Branch**: Not reconstructed; the directory number is not evidence of a historical Git branch.
**Created**: 2026-12-29 (retrospective reconstruction date; not an original feature date)
**Status**: Retrospective baseline; describes current repository behavior, not a new feature proposal
**Input**: Original feature prompt unavailable; reconstructed from current source, OpenAPI, ADRs, tests, documentation, and available commit history.

> Story labels and ordering are traceability labels only. Historical priorities,
> delivery order, and original acceptance criteria are not available.

## User Scenarios & Testing

### User Story 1 - Upload and inspect document revisions (Priority: not reconstructed)

A client uploads a replacement binary and can inspect the resulting revision
history, including metadata snapshots and the binary for a selected revision.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Create a document, update its binary or metadata, then
read the revision list and download an older binary.

**Acceptance Scenarios**:

1. **Given** an active document, **When** a client uploads a replacement
   binary with the current ETag, **Then** a new revision is recorded and the
   current version advances.
2. **Given** a document with multiple revisions, **When** a client lists
   versions or gets a version-specific metadata/binary resource, **Then** the
   selected historical snapshot is returned while it remains retained.
3. **Given** a metadata update, **When** the client reads the resulting
   revision, **Then** it contains the metadata snapshot and references the
   same binary as before the metadata update.

### User Story 2 - Prevent stale writes (Priority: not reconstructed)

A client uses the latest quoted numeric ETag as `If-Match` for update and
delete requests so a stale write does not silently overwrite a newer revision.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Reuse an older ETag after a successful update and confirm
   that the stale request receives a precondition failure.

**Acceptance Scenarios**:

1. **Given** a current ETag, **When** the client updates metadata, replaces a
   binary, or deletes the document, **Then** the request is conditional on
   that version.
2. **Given** a stale, weak, wildcard, missing, or malformed `If-Match` value,
   **When** the client performs a conditional mutation, **Then** the request
   does not commit and returns a precondition failure.
3. **Given** two binary updates racing with the same expected version,
   **When** both attempt to commit, **Then** at most one advances that version;
   failed-upload cleanup must not remove the committed binary.

### Edge Cases

- `If-Match` accepts one quoted positive integer only; weak tags, `*`, lists,
  unquoted values, and missing values are rejected.
- Metadata-only updates increment the revision but do not reset the binary
  retention timestamp.
- Historical revisions are available only while the document remains active
  and retained; retention and deletion are described in feature 004.
- No version-restore endpoint is evidenced; historical reads do not imply a
  restore capability.

## Requirements

These are descriptive statements of the implemented baseline, not newly
approved scope.

### Functional Requirements

- **FR-001**: Initial binary creation records version 1; each
  `PUT /documents/{id}/binary` creates a new revision with its own immutable
  object key, media type, and size.
- **FR-002**: Each metadata update creates a new revision snapshot and
  preserves the current binary reference.
- **FR-003**: `GET /documents/{id}/versions` lists revisions;
  `GET /documents/{id}/versions/{version}` returns revision metadata; and
  `GET /documents/{id}/versions/{version}/binary` returns that revision's
  binary content.
- **FR-004**: Current document reads and successful mutations expose the
  current revision as a quoted numeric ETag.
- **FR-005**: Metadata update, binary replacement, and deletion require the
  exact current ETag in `If-Match`; stale preconditions return HTTP 412.
- **FR-006**: Conditional metadata commits in MongoDB compare the expected
  version as part of the write.

### Key Entities

- **Version**: Numbered metadata snapshot with timestamps, binary key,
  media type, and size.
- **ETag**: Quoted numeric representation of the current document version.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A successful binary replacement increments the version and
  leaves the prior binary retrievable by its historical version.
- **SC-002**: A request with a stale ETag receives HTTP 412 and does not
  replace the current revision.
- **SC-003**: Concurrent updates using one expected version cannot both
  commit as the next version.

These criteria describe observable behavior; no historical performance or
product metrics were found.

## Assumptions

- Revision history is part of the existing document API, not a separate
  restore or export subsystem.
- Physical revision removal follows feature
  [004-retention-pruning](../004-retention-pruning/spec.md).
- Document CRUD and catalog behavior is described in
  [001-document-lifecycle-catalog](../001-document-lifecycle-catalog/spec.md).
