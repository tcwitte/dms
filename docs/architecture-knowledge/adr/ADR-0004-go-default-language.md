# ADR-0004: Go as the default language

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS needs a default implementation language that supports efficient, maintainable
services while keeping the language choice consistent across the project.

## Considered Options

- Use Go by default.
- Select a different language independently for each application.

## Decision Outcome

Chosen option: Go is the default programming language because of its power,
simplicity, and efficiency. DMS is implemented in Go. A different language may
be used when there is a concrete reason, but the exception must be documented
in an ADR rather than introduced implicitly.

## Consequences

- New DMS services and tools should use Go unless an accepted ADR documents an
  exception.
- Contributors should prefer Go's standard library where it adequately meets
  the need; dependency decisions are covered by
  [ADR-0005](ADR-0005-minimize-dependencies.md).
- Documented exceptions remain possible when they provide a clear architectural
  benefit.
