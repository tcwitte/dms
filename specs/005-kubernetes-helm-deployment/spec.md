# Feature Specification: Helm and Kubernetes deployment

**Feature Branch**: Not reconstructed; the directory number is not evidence of a historical Git branch.
**Created**: 2026-12-29 (retrospective reconstruction date; not an original feature date)
**Status**: Retrospective baseline; describes current repository behavior, not a new feature proposal
**Input**: Original feature prompt unavailable; reconstructed from current source, chart, ADRs, tests, documentation, and available commit history.

> Story labels and ordering are for traceability only. No historical deployment
> priority, sequence, or original acceptance criteria is inferred.
> This retrospective baseline records the deployment profile as it existed
> when reconstructed. Pluggable providers and the opt-in Azurite profile are
> specified separately in [feature 006](../006-pluggable-object-storage/spec.md);
> this baseline does not claim that later functionality existed at
> reconstruction time.

## User Scenarios & Testing

### User Story 1 - Run a local DMS environment on kind (Priority: not reconstructed)

A developer deploys the chart to the checked-in kind cluster configuration
with local MongoDB, MinIO, and Keycloak dependencies and uses the API through
the local NodePort.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Follow the local setup in the README, render/lint the
kind values, and verify the resulting API/cluster behavior.

**Acceptance Scenarios**:

1. **Given** Docker, kind, kubectl, and Helm, **When** the documented local
   setup is applied, **Then** the chart deploys the API and local dependencies.
2. **Given** local Keycloak and MinIO, **When** the local initialization jobs
   complete, **Then** the configured identity realm and S3 bucket are
   available to the API.
3. **Given** the kind profile, **When** the API is exposed, **Then** it uses
   the configured local NodePort and OIDC issuer.

### User Story 2 - Deploy with external production services (Priority: not reconstructed)

An operator uses the production values as an example to deploy DMS against
externally managed MongoDB, S3-compatible storage, and OIDC, with Kubernetes
credentials and ingress/TLS supplied by the environment.

**Why this priority**: No historical priority evidence is available.

**Independent Test**: Render and lint the production overlay and verify that
local dependencies are disabled and the external configuration/Secret
references are present.

**Acceptance Scenarios**:

1. **Given** production values and a pre-created credentials Secret, **When**
   the chart is rendered, **Then** it does not install local MongoDB, MinIO,
   or Keycloak.
2. **Given** external issuer, service host, and TLS Secret configuration,
   **When** the chart is rendered, **Then** the Ingress and API configuration
   reference those deployment settings.
3. **Given** the default enabled prune CronJob, **When** Kubernetes schedules
   it, **Then** it invokes the same application image with the `prune`
   argument.

### Edge Cases

- The local API pod needs a configured host alias and advertised Keycloak host
  to keep the OIDC issuer consistent.
- `credentials.create` is restricted to local development; production uses a
  pre-created Secret.
- The chart describes example settings; production endpoints, secrets,
  ingress class, TLS, resources, and identity configuration remain operator
  inputs.
- Actual live-cluster behavior is not inferred from lint or rendered manifests.

## Requirements

These are descriptive statements of the implemented baseline, not newly
approved scope or a production-readiness guarantee.

### Functional Requirements

- **FR-001**: Package the DMS API and prune job as Helm/Kubernetes resources.
- **FR-002**: Support a local kind profile with MongoDB, MinIO, Keycloak,
  bucket initialization, and local API exposure.
- **FR-003**: Provide a production example profile with local dependencies
  disabled, external service configuration, a pre-created credentials Secret,
  and ingress/TLS settings.
- **FR-004**: Configure the API container with OIDC issuer/audience,
  MongoDB, S3, upload limit, probes, and resource settings.
- **FR-005**: Schedule `dms prune` as a configurable Kubernetes CronJob. The
  current defaults are enabled, `0 2 * * *` in `Etc/UTC`, `Forbid`
  concurrency, a 300-second starting deadline, a 3600-second active deadline,
  backoff limit 2, and one successful/failed Job retained.
- **FR-006**: Keep local fixed credentials for development only; do not
  present them as production credentials.

### Key Entities

- **Deployment profile**: Helm values selecting local kind services or
  external production dependencies.
- **Credentials Secret**: Kubernetes Secret supplying MongoDB and optional
  object-store credentials to API and prune workloads.
- **Prune CronJob**: Scheduled Kubernetes job that invokes the DMS image's
  `prune` command.

## Success Criteria

### Measurable Outcomes

- **SC-001**: The chart lints with default, kind, and production values.
- **SC-002**: Kind rendering includes the configured local dependencies and
  local OIDC/NodePort settings.
- **SC-003**: Production rendering disables local dependencies and renders
  external ingress/Secret configuration.
- **SC-004**: The scheduled prune workload references the DMS image and
  invokes `prune`.

These are repository-level checks, not claims that a live production
environment was deployed.

## Assumptions

- The kind profile is a development environment, not a production topology.
- The production values file is an example overlay, not a turnkey deployment
  or evidence of any provider-specific production environment.
- Prune behavior itself is described in
  [004-retention-pruning](../004-retention-pruning/spec.md).
