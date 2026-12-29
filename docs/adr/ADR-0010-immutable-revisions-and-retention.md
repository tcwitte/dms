# ADR-0010: Immutable revisions and retention

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

**Storage provider note:** The S3-compatible implementation described here
was the original provider choice. DMS ADR-0011 extends these same immutable
object and retry-safe pruning semantics to the supported Azure Blob adapter.

## Context and Problem Statement

DMS must preserve document history while allowing expired or deleted content to
be permanently removed. Pruning spans MongoDB metadata and S3-compatible
objects, so partial failures must not make incomplete history appear active.

## Considered Options

- Keep immutable revisions and remove eligible data through a retryable prune
  process.
- Overwrite prior content or synchronously hard-delete it during API requests.

## Decision Outcome

Chosen option: each binary upload and metadata update creates a new immutable
revision. A document's retention period is measured from its latest binary
upload; metadata updates do not restart that period. API deletion is a soft
delete and makes the document immediately eligible for pruning.

Pruning is performed by the `dms prune` command, scheduled by a Kubernetes
CronJob at 02:00 UTC by default. A pruning claim hides the document from normal
reads and lists. The claim remains until pruning succeeds, including after a
worker lease expires; a retry may replace an expired claim. Claim tokens fence
stale workers from deleting metadata under a newer claim. Objects are deleted
before metadata, and failed or partial work is retried rather than restoring
visibility to a document whose binaries may already be gone.

## Consequences

- Historical revisions are available until pruning removes the document.
- Pruning is asynchronous; soft-deleted and expired documents may remain in
  storage until a scheduled or manually started run succeeds.
- Operators must monitor prune failures and provide suitable backup and
  retention policies for both storage systems.
- Because MongoDB and object storage do not share a transaction, object
  deletion and metadata removal must remain safe to retry.
