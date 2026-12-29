# Implementation Plan: OIDC-authenticated API access

**Branch**: Not reconstructed (retrospective baseline)
**Date**: 2026-12-29 (reconstruction date, not original delivery date)
**Spec**: [spec.md](./spec.md)

## Summary

The current service builds an OIDC verifier from configured issuer and audience
and wraps the HTTP mux with authentication middleware. `/healthz` is
explicitly exempted. The middleware verifies bearer tokens and then passes
the request through; it does not implement user-, role-, or tenant-based
authorization.

## Technical Context

**Language/Version**: Go 1.27.5 (`go.mod`)
**Primary Dependencies**: `github.com/coreos/go-oidc/v3`; Go HTTP standard library
**Storage**: Authentication middleware does not persist identities or authorization state.
**Testing**: Go tests verify valid/invalid tokens, issuer/audience/signature, and rejection of an untrusted signing key.
**Target Platform**: DMS HTTP API in the configured deployment environment
**Project Type**: Backend HTTP API
**Performance Goals**: No authentication latency or throughput target found.
**Constraints**: `OIDC_ISSUER` and `OIDC_AUDIENCE` are required; only `/healthz` bypasses token verification.
**Scale/Scope**: No authenticated-user, tenant, or request-volume target found.

## Constitution Check

- OIDC verification follows DMS ADR-0008.
- The configured identity-provider boundary is consistent with the landing-zone
  portability principle in architecture-knowledge ADR-0001.
- The current shared-access behavior is an explicit limitation of ADR-0008;
  no per-user authorization requirement is introduced here.
- No architecture decision is proposed by this retrospective map.

## Project Structure

```text
cmd/dms/main.go                 # Reads required issuer/audience configuration
internal/dms/oidc.go            # OIDC verifier and bearer middleware
internal/dms/http.go            # Applies middleware; registers /healthz
internal/dms/oidc_test.go       # Verifier acceptance/rejection tests
charts/dms/values*.yaml         # Local and production issuer/audience values
```

**Structure Decision**: Identity verification is an HTTP middleware boundary
configured by the service entry point. There is no separate authorization
policy module in the current implementation.

## Complexity Tracking

No deviation from accepted ADRs is proposed. The absence of per-user
authorization is kept explicit rather than filled in by assumption.

## Evidence and Reconstruction Limits

- Implementation: [oidc.go](../../internal/dms/oidc.go),
  [main.go](../../cmd/dms/main.go), and
  [http.go](../../internal/dms/http.go).
- Tests: [oidc_test.go](../../internal/dms/oidc_test.go) includes
  `TestOIDCAuthValidatesJWTIssuerAudienceAndSignature` and
  `TestOIDCAuthRejectsTokenSignedByUntrustedKey`.
- Contract and settings: [openapi.yaml](../../openapi.yaml),
  [values.yaml](../../charts/dms/values.yaml), and
  [values-production.yaml](../../charts/dms/values-production.yaml).
- Decision: [DMS ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md).
- Available source history records `bf12b62` (“Implement versioned DMS API”);
  it does not recover an original authentication prompt or prioritization.
