# Implementation Plan: Helm and Kubernetes deployment

**Branch**: Not reconstructed (retrospective baseline)
**Date**: 2026-12-29 (reconstruction date, not original delivery date)
**Spec**: [spec.md](./spec.md)

## Summary

The repository packages the Go service as a Helm chart. The default chart can
run against external services; a local kind overlay enables MongoDB, MinIO,
and Keycloak; a production example disables local dependencies and configures
external-service access and ingress/TLS. A configurable CronJob invokes the
same image's `prune` command.

This is a retrospective snapshot of the deployment before the provider
expansion in [feature 006](../006-pluggable-object-storage/spec.md). Its
S3-compatible statements describe the reconstructed baseline and are not the
current complete provider contract.

## Technical Context

**Language/Version**: Go 1.27.5 API image; Helm chart version 0.1.0
**Primary Dependencies**: Kubernetes, Helm 3, MongoDB, S3-compatible storage, OIDC provider
**Storage**: Persistent local MongoDB and MinIO for kind; external services expected by production example
**Testing**: Helm lint for default/kind/production profiles; CI also renders and validates manifests using kind server-side dry-run
**Target Platform**: Conformant Kubernetes cluster; local verification uses kind
**Project Type**: Go HTTP service with Helm deployment chart
**Performance Goals**: No deployment capacity or availability SLO found; resource values are chart defaults, not measured guarantees.
**Constraints**: Chart declares Kubernetes `>=1.27.0`; runtime requires MongoDB, S3-compatible storage, and configured OIDC; production uses externally supplied credentials.
**Scale/Scope**: Default chart replicas are 2; kind overlay sets 1; no production scale target is documented.

## Constitution Check

- Kubernetes compute follows architecture-knowledge ADR-0002.
- Landing-zone neutrality and standard service interfaces follow
  architecture-knowledge ADR-0001/0003 and DMS ADR-0006.
- OIDC and retention/prune behavior follow DMS ADR-0008/0010.
- Local kind components are developer conveniences, not production
  requirements.
- No new architecture decision is proposed.

## Project Structure

```text
charts/dms/
├── Chart.yaml
├── values.yaml                 # Common defaults and prune settings
├── values-kind.yaml            # Local MongoDB/MinIO/Keycloak profile
├── values-production.yaml      # External services and ingress/TLS example
└── templates/
    ├── deployment.yaml
    ├── cronjob.yaml
    ├── ingress.yaml
    ├── secret.yaml
    └── local-*.yaml            # Local dependency resources
kind/cluster.yaml
Dockerfile
cmd/dms/main.go                 # API and dms prune entry points
```

**Structure Decision**: Helm values select local dependencies and exposure;
the same Go image serves the API or runs the prune command. Deployment
configuration supplies external endpoints and credentials.

## Complexity Tracking

No deviation from accepted architecture decisions is proposed. This plan only
records the current profiles and resource definitions.

## Evidence and Reconstruction Limits

- Chart sources: [Chart.yaml](../../charts/dms/Chart.yaml),
  [values.yaml](../../charts/dms/values.yaml),
  [values-kind.yaml](../../charts/dms/values-kind.yaml),
  [values-production.yaml](../../charts/dms/values-production.yaml),
  [Deployment](../../charts/dms/templates/deployment.yaml), and
  [CronJob](../../charts/dms/templates/cronjob.yaml).
- Local and operator instructions: [README.md](../../README.md),
  [kind cluster config](../../kind/cluster.yaml), and
  [cmd/dms/main.go](../../cmd/dms/main.go).
- Decisions: architecture-knowledge
  [ADR-0001](../../docs/architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md),
  [ADR-0002](../../docs/architecture-knowledge/adr/ADR-0002-kubernetes-compute.md),
  [ADR-0003](../../docs/architecture-knowledge/adr/ADR-0003-open-source-databases.md),
  DMS [ADR-0006](../../docs/adr/ADR-0006-dms-metadata-and-binary-storage.md),
  [ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md), and
  [ADR-0010](../../docs/adr/ADR-0010-immutable-revisions-and-retention.md).
- Available history records `bf06cbe` (“Add kind Kubernetes deployment”);
  it does not recover the original deployment prompt or order of feature work.
- Helm lint for default, kind, and production values passed during this
  reconstruction. A live Kubernetes cluster was not used here; the repository
  CI workflow defines the separate kind server-side validation.
