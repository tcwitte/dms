# Feature Specification: OIDC-authenticated API access

**Feature Branch**: Not reconstructed; the directory number is not evidence of a historical Git branch.
**Created**: 2026-12-29 (retrospective reconstruction date; not an original feature date)
**Status**: Retrospective baseline; describes current repository behavior, not a new feature proposal
**Input**: Original feature prompt unavailable; reconstructed from current source, OpenAPI, ADRs, tests, documentation, and available commit history.

> Story labels and ordering are for traceability only. No historical
> prioritization or user prompt is inferred.

## User Scenarios & Testing

### User Story 1 - Access the API with an OIDC bearer token (Priority: not reconstructed)

A caller presents a bearer JWT issued for the configured OIDC issuer and
audience before using DMS document endpoints.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Send requests with missing, invalid, wrong-audience,
untrusted-signature, and valid tokens to a protected endpoint.

**Acceptance Scenarios**:

1. **Given** a missing or invalid bearer JWT, **When** a caller requests a
   protected DMS endpoint, **Then** the API returns HTTP 401 and a Bearer
   challenge.
2. **Given** a valid JWT whose signature, issuer, and audience are accepted,
   **When** a caller requests a protected endpoint, **Then** authentication
   middleware allows the request to reach the handler.
3. **Given** a request to `/healthz`, **When** it has no bearer token,
   **Then** the health endpoint remains accessible.

### User Story 2 - Use shared authenticated access (Priority: not reconstructed)

Any caller whose token passes the configured OIDC verification uses the
existing shared DMS document-access model. The current baseline does not
derive per-user, role, or tenant permissions from token claims.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Verify the handler's only access gate is token
verification and compare that behavior with DMS ADR-0008. This describes the
current shared-access model; it does not propose a new authorization feature.

**Acceptance Scenarios**:

1. **Given** an authenticated caller, **When** the request reaches a document
   route, **Then** this baseline contains no per-user or tenant authorization
   decision after token verification.
2. **Given** a proposal to distinguish document access by user, role, or
   tenant, **When** planning that work, **Then** it is treated as a material
   change to the accepted access model, not as existing behavior.

### Edge Cases

- Invalid issuer/audience/signature and malformed or absent bearer credentials
  are rejected.
- `/healthz` is excluded from bearer-token verification.
- Authentication means token verification only; it does not establish
  document-level authorization, tenant isolation, or actor-attributed audit
  behavior.

## Requirements

These are descriptive statements of the implemented baseline, not newly
approved scope.

### Functional Requirements

- **FR-001**: All API routes except `/healthz` require a bearer JWT.
- **FR-002**: JWT verification uses OIDC discovery and published signing keys
  for the configured issuer and the configured audience.
- **FR-003**: Failed token verification returns HTTP 401 with
  `WWW-Authenticate: Bearer`.
- **FR-004**: The API does not currently enforce per-user, role-based, or
  tenant-scoped document authorization; authenticated callers share access.
- **FR-005**: The running service requires `OIDC_ISSUER` and
  `OIDC_AUDIENCE` configuration.

### Key Entities

- **OIDC issuer**: Configured identity provider whose discovery and signing
  keys are used for verification.
- **Bearer JWT**: Caller credential verified for signature, issuer, audience,
  and token validity; no authorization policy is inferred from its subject.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Requests without a valid token cannot reach protected handlers.
- **SC-002**: Requests with an accepted token can reach protected handlers.
- **SC-003**: `/healthz` remains accessible without a bearer token.
- **SC-004**: No feature statement in this baseline implies per-user or
  tenant-level access control.

No historical authentication SLO or compliance target was found.

## Assumptions

- Identity-provider setup, user provisioning, and token issuance are external
  to the DMS service.
- Future authorization changes require a new or superseding ADR, as described
  in [DMS ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md).
- Document operations are described in
  [001-document-lifecycle-catalog](../001-document-lifecycle-catalog/spec.md).
