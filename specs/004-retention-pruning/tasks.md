# Retrospective Baseline Tasks: Retention and retry-safe pruning

**Input**: [spec.md](./spec.md) and current repository evidence.

> Task IDs are assigned for traceability in this reconstruction only. They
> are not historical execution order, dependency, owner, or completion-date
> evidence. `[x]` means current code/docs/tests support the baseline item.

## Current implementation represented by this baseline

- [x] T001 [US1] Compute active-document expiry from latest binary upload time and retention days; leave the clock unchanged for metadata-only updates.
- [x] T002 [US2] Make soft-deleted documents immediately eligible and hide deleted/claimed documents from normal reads and lists.
- [x] T003 [US2] Claim eligible documents, delete their revision object keys, then conditionally delete metadata.
- [x] T004 [US2] Keep failed prune work hidden and retry it after partial object deletion.
- [x] T005 [US3] Permit the 30-minute claim lease to be replaced after expiry and fence stale workers with claim tokens.
- [x] T006 [US2] Expose operator command `dms prune` and schedule it from the Helm CronJob.

## Existing verification evidence

- [x] T007 [US1] `TestPruneDeletesObjectsAndMetadata` covers the expiry boundary.
- [x] T008 [US2] `TestSoftDeletedDocumentIsImmediatelyPruneEligible` and `TestPartialPruneKeepsDocumentHiddenUntilRetryCompletes` cover immediate eligibility and retry after partial failure.
- [x] T009 [US3] `TestPruneTokenKeepsDocumentHiddenAfterLeaseExpiry` and `TestExpiredPruneWorkerCannotReleaseOrDeleteNewClaim` cover visibility and stale-token fencing.
- [x] T010 [US3] `TestMongoPruneLeaseFencingAndVisibility` exists for live MongoDB behavior.
- [ ] T011 [US3] The live MongoDB integration test did not run in the current verification because `MONGO_TEST_URI` was not set; repository-level tests use an in-memory repository.

The current Go test suite passed with the MongoDB integration test skipped. No original task checklist was available.

## Requirement traceability

| Requirement / criterion | Evidence task IDs |
|---|---|
| FR-001, FR-002 | T001 |
| FR-003 | T002 |
| FR-004 | T003 |
| FR-005 | T004 |
| FR-006, FR-007 | T005 |
| FR-008 | T006 |
| SC-001 | T007 |
| SC-002 | T008 |
| SC-003, SC-004 | T009, T010 |
