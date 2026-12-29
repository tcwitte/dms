# Cross-Application Architecture Knowledge

This directory contains accepted architecture principles intended to apply
across multiple applications. Records use the
[MADR](https://adr.github.io/madr/) format. A later decision that changes an
accepted principle should supersede it rather than silently rewriting history.

These records currently live in the DMS repository as an interim arrangement.
They are not automatically shared with, or adopted by, another application or
repository. Each application should explicitly establish which shared records
it adopts and keep application-specific decisions in its own SDD/ADR context.

The decisions below were reconstructed from approved plans and implementation
context. Any rationale identified as inferred is a reasoned explanation, not a
verbatim user decision. Record dates indicate when they were written down here,
not necessarily when the choice was first made.

## Principles

| ADR | Decision |
|---|---|
| [ADR-0001: Landing-zone neutrality](ADR-0001-landing-zone-neutrality.md) | Keep application architecture portable across landing zones. |
| [ADR-0002: Kubernetes for compute](ADR-0002-kubernetes-compute.md) | Use Kubernetes as the application compute platform. |
| [ADR-0003: Open-source database software](ADR-0003-open-source-databases.md) | Prefer standard PostgreSQL or MongoDB behavior; compatible managed services are allowed. |
| [ADR-0004: Go as the default language](ADR-0004-go-default-language.md) | Use Go by default, with documented exceptions. |
| [ADR-0005: Minimize dependencies](ADR-0005-minimize-dependencies.md) | Keep dependencies to the minimum needed to reduce supply-chain risk. |

## Application-specific records

DMS-specific decisions are recorded separately in
[`docs/adr`](../../adr/README.md). Their identifiers share the same sequence
for continuity, but their scope is limited to DMS.
