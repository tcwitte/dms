# ADR-0002: Kubernetes for compute

**Status:** Accepted
**Date:** 2026-12-27 (recorded)

## Context and Problem Statement

DMS needs a compute platform that can be used across the landing zones targeted
by the project, rather than relying on a provider-specific application runtime.

## Considered Options

- Run application workloads on Kubernetes.
- Couple application compute to a provider-specific runtime.

## Decision Outcome

Chosen option: use Kubernetes for application compute. The production-facing
deployment must run on a conformant Kubernetes cluster; Kubernetes is the
common compute contract across landing zones.

DMS packages its API deployment and scheduled pruning workload as Kubernetes
resources in a Helm chart. The nightly prune task is a Kubernetes CronJob. The
kind cluster is a local development and verification environment, not a
production landing-zone requirement or a dependency on kind.

**Inferred rationale:** Kubernetes provides a broadly available control plane
and workload model without binding the application to one cloud's compute
service.

## Consequences

- A target landing zone must provide Kubernetes and its required cluster
  services.
- Kubernetes resources and the Helm chart must remain suitable for the
  supported clusters; environment-specific settings belong in chart values.
- Cluster administration and availability remain platform responsibilities.
