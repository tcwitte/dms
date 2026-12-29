# Retrospective Baseline Tasks: Binary history and optimistic concurrency

**Input**: [spec.md](./spec.md) and current repository evidence.

> Task IDs are retrospective traceability labels, not recovered historical
> order, dependencies, owners, or dates. `[x]` means the behavior or evidence
> is present in the current repository; it does not imply a past task sequence.

## Current implementation represented by this baseline

- [x] T001 [US1] Record an initial version and immutable object key when creating a document.
- [x] T002 [US1] Create a new version on binary upload and metadata update; retain version metadata and historical binary references.
- [x] T003 [US1] Expose version list, metadata, current binary, and historical binary endpoints.
- [x] T004 [US2] Return quoted numeric ETags and enforce `If-Match` on metadata update, binary update, and delete.
- [x] T005 [US2] Commit MongoDB revision changes conditionally on the expected version; clean up an uncommitted uploaded object.

## Existing verification evidence

- [x] T006 [US1] `TestRevisionHistoryAndRetentionClock` checks version advancement, metadata snapshots, retained old binary, and stale update rejection.
- [x] T007 [US2] `TestIfMatchRequiresSingleStrongVersionETag` checks accepted and rejected header forms.
- [x] T008 [US2] `TestConcurrentBinaryUploadsUseDistinctCleanupKeys` verifies one racing update succeeds and the other is stale without deleting the committed object.

The current Go test run passed. No original task checklist or historical ordering was available.

## Requirement traceability

| Requirement / criterion | Evidence task IDs |
|---|---|
| FR-001 | T001 |
| FR-002 | T002 |
| FR-003 | T003 |
| FR-004, FR-005 | T004 |
| FR-006 | T005 |
| SC-001 | T006 |
| SC-002 | T007 |
| SC-003 | T008 |
