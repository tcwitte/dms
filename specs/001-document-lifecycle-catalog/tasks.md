# Retrospective Baseline Tasks: Document lifecycle and catalog

**Input**: [spec.md](./spec.md) and current repository evidence.

> This is a retrospective implementation inventory, not an original task
> breakdown. Task IDs are traceability labels only: no historical task order,
> dependencies, owners, or completion dates are inferred. `[x]` means the
> current repository evidence supports the behavior; it does not claim that
> work was originally performed in this order.

## Current implementation represented by this baseline

- [x] T001 [US1] Create documents from required multipart metadata and initial binary in `internal/dms/http.go` and `internal/dms/service.go`.
- [x] T002 [US1] Retrieve active document metadata by ID in `internal/dms/http.go` and `internal/dms/mongo.go`.
- [x] T003 [US2] Update exactly one editable metadata field and soft-delete with the current version precondition.
- [x] T004 [US3] Filter active documents by author/name, timestamp bounds, and limit/offset in `internal/dms/mongo.go`.
- [x] T005 [US1] Describe document creation and retrieval in `openapi.yaml`.
- [x] T006 [US2] Describe metadata update and delete preconditions in `openapi.yaml`.
- [x] T007 [US3] Describe list filters and pagination in `openapi.yaml`.
- [x] T008 [US2] Record metadata changes as revisions, as mapped in [feature 002](../002-binary-version-concurrency/spec.md).

## Existing verification evidence

- [x] T009 [US2] `TestSoftDeleteHidesDocument` verifies a deleted document is not returned by ordinary get.
- [x] T010 [US2] `TestMetadataUpdateRejectsMultipleFieldsAndTrailingJSON` verifies selected HTTP validation cases.
- [x] T011 [US3] `TestListRejectsUnlimitedZeroLimit` verifies rejection of `limit=0`.
- [ ] T012 Dedicated tests for successful HTTP creation/get, exact filter results, and timestamp-boundary pagination are not present in the current test files; those behaviors are evidenced by code and OpenAPI, not by those tests.

The current Go test run passed. No original task checklist was available.

## Requirement traceability

| Requirement / criterion | Evidence task IDs |
|---|---|
| FR-001, FR-002 | T001, T002, T005 |
| FR-003, FR-004 | T003, T006 |
| FR-005, FR-006 | T004, T007 |
| FR-007 | T008 |
| SC-001 | T001, T002 |
| SC-002 | T004, T007 |
| SC-003 | T003, T009 |
