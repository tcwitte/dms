# Retrospective Baseline Tasks: OIDC-authenticated API access

**Input**: [spec.md](./spec.md) and current repository evidence.

> Task IDs do not represent historical sequence, ownership, or dates. `[x]`
> marks behavior or verification evidence present in the current repository.

## Current implementation represented by this baseline

- [x] T001 [US1] Require configured OIDC issuer and audience when starting the API.
- [x] T002 [US1] Verify bearer JWTs using OIDC discovery and the provider's published signing keys.
- [x] T003 [US1] Apply authentication middleware to API handlers and leave `/healthz` unauthenticated.
- [x] T004 [US2] Preserve the existing shared authenticated-caller access model; do not imply per-user or tenant authorization.

## Existing verification evidence

- [x] T005 [US1] `TestOIDCAuthValidatesJWTIssuerAudienceAndSignature` checks valid credentials and rejection of missing, malformed, or wrong-audience tokens.
- [x] T006 [US1] `TestOIDCAuthRejectsTokenSignedByUntrustedKey` checks signature rejection.
- [x] T007 [US2] DMS ADR-0008 and current middleware code substantiate shared access without per-user document authorization.

The current Go test run passed. No historical task or user-story priority record was available.

## Requirement traceability

| Requirement / criterion | Evidence task IDs |
|---|---|
| FR-001, FR-005 | T001 |
| FR-002, FR-003 | T002 |
| FR-004 | T004 |
| SC-001, SC-002 | T002, T005, T006 |
| SC-003 | T003 |
| SC-004 | T004, T007 |
