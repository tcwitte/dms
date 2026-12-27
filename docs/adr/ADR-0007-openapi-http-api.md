# ADR-0007: OpenAPI-described HTTP API

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS exposes document operations to clients. The API needs an interoperable
contract that can be reviewed and used independently of the Go implementation.

## Considered Options

- Expose an HTTP API and document it with OpenAPI.
- Expose an undocumented or provider-specific interface.

## Decision Outcome

Chosen option: expose DMS functionality through an HTTP API described by the
repository's `openapi.yaml`. The API includes document metadata, binary and
revision operations. The current implementation uses Go's standard HTTP and
JSON libraries where practical.

The OpenAPI description and implementation must be kept consistent when routes,
request/response behavior, or preconditions change.

**Inferred rationale:** a checked-in OpenAPI contract supports client
interoperability and makes API changes reviewable.

## Consequences

- API changes require corresponding OpenAPI updates.
- The documented contract is part of the deliverable and should be validated
  alongside implementation changes.
- The HTTP API is independent of the Kubernetes deployment mechanism.
