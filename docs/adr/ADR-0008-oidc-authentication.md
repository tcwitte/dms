# ADR-0008: OIDC authentication

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS API operations need authentication that can integrate with an external
identity provider without coupling the service to one provider's proprietary
token-validation interface.

## Considered Options

- Validate bearer JWTs using standard OIDC discovery and signing keys.
- Accept unauthenticated API requests or bind authentication to a provider-
  specific service.

## Decision Outcome

Chosen option: validate bearer JWTs using OIDC discovery and the provider's
published signing keys, with the issuer and expected audience configured for
the deployment. All API routes except `/healthz` require a valid token.
Authenticated callers currently share access to documents; DMS does not define
per-user document authorization.

## Consequences

- Deployments must configure an OIDC issuer and audience and provide network
  access to the discovery and key endpoints.
- Identity-provider configuration and token issuance remain outside DMS.
- Adding per-user or role-based authorization would change the current access
  model and should be documented in a new or superseding ADR.
