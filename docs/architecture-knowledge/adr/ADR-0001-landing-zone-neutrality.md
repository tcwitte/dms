# ADR-0001: Landing-zone neutrality

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS is intended to be deployable in different organizational landing zones.
Coupling application behavior to one cloud provider or its proprietary services
would make moving or operating the application in another landing zone harder.

## Considered Options

- Keep application architecture neutral across landing zones.
- Bind the application to a particular provider's services and APIs.

## Decision Outcome

Chosen option: keep application architecture landing-zone-neutral. Applications
should depend on portable platforms and standard interfaces, with environment-
specific endpoints, credentials, and deployment settings supplied through
configuration. This is a portability goal, not a claim that every landing zone
has identical operational capabilities.

For DMS, the Kubernetes and database principles are specified in
[ADR-0002](ADR-0002-kubernetes-compute.md) and
[ADR-0003](ADR-0003-open-source-databases.md). DMS-specific storage and
identity choices are recorded in
[ADR-0006](../../adr/ADR-0006-dms-metadata-and-binary-storage.md) and
[ADR-0008](../../adr/ADR-0008-oidc-authentication.md).

**Inferred rationale:** standard interfaces reduce application-specific
provider coupling and leave landing-zone-specific integration at deployment
boundaries.

## Consequences

- Application configuration and deployment artifacts must not assume a single
  cloud provider.
- Each supported landing zone still needs to provide the required platform and
  compatible services.
- Portability can constrain use of provider-specific features; any exception
  should be documented and justified by an ADR.
