# ADR-0009: Optimistic concurrency

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

Concurrent updates to a document must not silently overwrite a change made
since a client last read the document.

## Considered Options

- Require clients to supply the current document revision as an HTTP
  precondition.
- Allow last-write-wins updates without a revision check.

## Decision Outcome

Chosen option: use optimistic concurrency with ETags. DMS returns the current
revision as a quoted numeric ETag; update and delete requests must send that
exact value in `If-Match`. A stale precondition is rejected with HTTP 412.
MongoDB updates condition on the expected revision so the check and write are
atomic at the metadata record.

## Consequences

- Clients performing updates or deletion must first obtain the current ETag and
  handle a precondition failure by re-reading and reconciling.
- API documentation must describe the ETag and `If-Match` contract.
- Creating a new document does not require an existing ETag.
