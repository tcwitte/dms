# ADR-0003: Open-source database software

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

Applications need persistent databases without making a proprietary,
provider-specific database feature a prerequisite for deployment in a landing
zone.

## Considered Options

- Prefer free and open-source database software with standard behavior.
- Require proprietary database products or vendor-specific extensions.

## Decision Outcome

Chosen option: prefer free and open-source database software. PostgreSQL and
MongoDB are the preferred database choices for DMS applications; an individual
application selects the one that fits its data and access patterns and does not
need to deploy both.

A managed database service is allowed when it preserves standard PostgreSQL or
MongoDB behavior and the application does not depend on proprietary extensions.
The service's managed nature does not by itself make it incompatible.

**Inferred rationale:** these choices make database capabilities available in
more landing zones and reduce dependence on vendor-specific interfaces.

## Consequences

- Applications should use portable database features and standard connection
  configuration.
- A managed service must be evaluated for behavioral compatibility, not just
  protocol or product naming.
-   DMS currently uses MongoDB for metadata; see
  [ADR-0006](../../adr/ADR-0006-dms-metadata-and-binary-storage.md).
