# Feature Specification: Local Dev Container workflow

**Feature Branch**: `tcwitte-devcontainer-local-workflow`
**Created**: 2026-12-29
**Status**: Approved
**Input**: User-approved workflow: Compose inside the VS Code Dev Container is
the default local development environment; kind remains optional locally and
provides deployment validation in CI.

## User Scenarios & Testing

### User Story 1 - Start the API and local dependencies with minimal setup (P1)

A contributor opens the repository in its Dev Container and gets the matching
Go toolchain plus local MongoDB, MinIO, and Keycloak. The contributor runs the
API and Go commands from the workspace container and uses Bruno's existing
collection against those services.

**Independent Test**: Compose validates and starts the services; Go tests and
build run in the workspace image; the Bruno collection can request a token
from the imported local realm and exercise the API.

**Acceptance Scenarios**:

1. **Given** Docker Desktop, VS Code, and the Dev Containers extension,
   **When** a contributor reopens the repository in the container, **Then**
   MongoDB, MinIO with its `dms` bucket, and Keycloak with the checked-in
   development realm start without installing Go or Node on the host.
2. **Given** the workspace container is running, **When** a contributor runs
   Go tests/build or the documented Bruno collection command, **Then** the
   commands use the workspace source and local services.
3. **Given** the contributor stops the Compose stack, **When** they choose
   whether to remove named volumes, **Then** they can preserve or explicitly
   delete local MongoDB and MinIO data.

### User Story 2 - Validate the deployed chart without a persistent test environment (P1)

CI creates an ephemeral kind cluster with Kubernetes v1.37.0, builds and loads
the DMS image, installs the existing kind Helm profile, and confirms that the
deployed API is healthy and still enforces authentication.

**Independent Test**: The CI workflow deploys the chart to kind v1.37.0, waits
for API and local dependencies, then checks `/healthz` and the unauthenticated
response from a protected API route.

**Acceptance Scenarios**:

1. **Given** the CI job, **When** the chart is deployed, **Then** the ephemeral
   cluster runs the configured API, MongoDB, MinIO, and Keycloak workloads.
2. **Given** the deployed API, **When** CI checks its health and an
   unauthenticated document request, **Then** health succeeds and the protected
   route remains unauthorized.
3. **Given** a contributor wants local Kubernetes verification, **When** they
   choose kind, **Then** they run it outside the Dev Container using host
   Docker Desktop, kind, kubectl, and Helm.

## Edge Cases

- The workspace container must not receive the host Docker socket, use
  Docker-in-Docker, or require privileged mode.
- Compose service credentials and the checked-in Keycloak realm credentials
  are development-only and must never be treated as production configuration.
- MongoDB and MinIO data persists in named volumes until explicitly removed.
- A local Compose startup failure must surface as a failed dependency rather
  than silently starting the API without its required services.
- CI must use the existing chart, kind configuration, and Kubernetes v1.37.0;
  it must not create or depend on a persistent test environment.

## Requirements

### Functional Requirements

- **FR-001**: The repository MUST provide a shared Compose project for the
  workspace container, MongoDB, MinIO, and Keycloak with the existing local
  realm configuration.
- **FR-002**: The Dev Container MUST provide Go 1.27.5, matching `go.mod` and
  the production Docker build, and the Node runtime needed to invoke Bruno CLI.
- **FR-003**: The API, Go commands, and Bruno collection MUST be runnable from
  the workspace container using Compose service addresses and local-only
  development credentials.
- **FR-004**: The Dev Container MUST NOT mount the host Docker socket, enable
  Docker-in-Docker, or run privileged.
- **FR-005**: Documentation MUST describe prerequisites, startup, API/Go/Bruno
  commands, shutdown and data cleanup, and the distinction between Compose
  development and optional kind validation.
- **FR-006**: CI MUST install the chart into an ephemeral kind cluster pinned
  to Kubernetes v1.37.0 and run a practical deployment smoke check.
- **FR-007**: The local kind workflow MUST remain optional, run outside the
  Dev Container, and preserve the existing Helm chart and storage profiles.
- **FR-008**: OIDC issuer/audience validation and existing Bruno/API behavior
  MUST remain unchanged; no production credentials may be added.

## Key Entities

- **Workspace container**: The Go/Node development environment bound to the
  checked-out source, without access to the host Docker daemon.
- **Local dependency services**: Compose-managed MongoDB, MinIO, bucket
  initialization, and Keycloak realm used for development and Bruno checks.
- **Ephemeral CI cluster**: A per-run kind v1.37.0 cluster used to validate
  rendered and deployed Kubernetes resources and the API's basic behavior.

## Success Criteria

- **SC-001**: A contributor with Docker Desktop, VS Code, and Dev Containers
  can run Go checks and Bruno from the workspace container without installing
  Go or Node on the host.
- **SC-002**: Compose provides the same local API dependencies used by the
  existing kind profile, while preserving the original kind workflow.
- **SC-003**: CI deploys the real API image and Helm chart to kind v1.37.0 and
  verifies healthy and authenticated API behavior before the job ends.
- **SC-004**: The Dev Container configuration contains no Docker socket mount,
  privileged setting, or Docker-in-Docker service.

## Architecture Decisions

- Kubernetes remains the application compute target; Compose is only the
  local developer dependency harness. See architecture-knowledge
  [ADR-0001](../../docs/architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md)
  and [ADR-0002](../../docs/architecture-knowledge/adr/ADR-0002-kubernetes-compute.md).
- Use MongoDB behavior and Go by default, with no additional runtime
  application dependency. See architecture-knowledge
  [ADR-0003](../../docs/architecture-knowledge/adr/ADR-0003-open-source-databases.md),
  [ADR-0004](../../docs/architecture-knowledge/adr/ADR-0004-go-default-language.md),
  and [ADR-0005](../../docs/architecture-knowledge/adr/ADR-0005-minimize-dependencies.md).
- Compose uses the existing provider-neutral application configuration and
  MinIO S3-compatible adapter. It does not change the provider decision in
  [DMS ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md).
- OIDC verification remains the same issuer-and-audience validation required
  by [DMS ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md).
- Kubernetes chart behavior and local kind profile remain intact; no new
  architecture decision or persistent test environment is introduced.
