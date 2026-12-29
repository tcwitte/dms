# Implementation Plan: Local Dev Container workflow

**Branch**: `tcwitte-devcontainer-local-workflow` | **Date**: 2026-12-29
| **Spec**: [spec.md](./spec.md)

## Summary

Use the root Compose project as the shared service definition for VS Code's
Dev Container and local dependencies. Build a Go 1.27.5 workspace image with
Node 22 supplied by the official Dev Container feature so contributors can
run the API, Go tooling, and pinned Bruno CLI from the same container. Keep
MongoDB and MinIO data in named volumes, import the existing Keycloak realm,
and use only its existing development credentials. Do not pass a Docker
socket or privileged capability into the workspace.

Keep local kind as an optional host-side workflow. Extend CI's existing
kind v1.37.0 server-side validation to build/load the API image, install the
kind profile, wait for the chart's workloads and bucket job, and verify API
health plus an unauthorized protected request.

## Technical Context

**Language/Version**: Go 1.27.5; Node 22 for Bruno CLI
**Primary Dependencies**: Docker Compose, VS Code Dev Containers, MongoDB 8,
MinIO, Keycloak 26.0.7, Bruno CLI 4.4.0, kind v0.33.0, Kubernetes v1.37.0,
Helm 3
**Storage**: MongoDB and MinIO named volumes in local Compose; kind-node
storage in the optional ephemeral local/CI cluster
**Testing**: Go test/vet/build from the workspace container, Bruno collection
against Compose services, Helm render/lint and kind deployment smoke in CI
**Target Platform**: Linux workspace container under Docker Desktop; Linux
GitHub Actions runner for kind deployment validation
**Project Type**: Go API with Helm deployment and local integration services
**Constraints**: No Docker socket, Docker-in-Docker, privileged workspace,
production credentials, OIDC validation weakening, or persistent test
environment. Local kind prerequisites stay on the host.
**Scope**: Add the default Compose/Dev Container workflow, update onboarding,
align Go image versions, and close the CI deploy-smoke gap; preserve storage
adapters, Helm behavior, feature 006, and retrospective feature 005.

## Constitution Check

- Compose is a developer harness only; the application remains Kubernetes
  deployed in accordance with architecture-knowledge ADR-0002.
- MongoDB behavior, Go, and minimal dependencies remain aligned with
  architecture-knowledge ADR-0003/0004/0005.
- The Compose API uses the existing storage factory and S3-compatible MinIO
  adapter; provider selection remains as defined by DMS ADR-0011.
- The Keycloak development realm is reused; API OIDC issuer and audience
  validation remains as defined by DMS ADR-0008.
- The existing chart and kind profile remain the deployment model. CI uses a
  disposable cluster, not a separately maintained test environment.
- No accepted architecture decision is changed; a new ADR is not warranted.

## Design

### Compose and Dev Container

The root `compose.yaml` defines a workspace service, MongoDB, MinIO, a
retry-safe bucket initialization job, Keycloak importing the existing
`charts/dms/files/dms-realm.json`, and a Keycloak readiness gate. The
workspace receives internal service URLs and local-only MinIO credentials.
Compose aliases `dms.localhost` to Keycloak and publishes its configured
issuer port so the API and Bruno use the same issuer value from the
workspace and host.

`.devcontainer/devcontainer.json` selects the Compose workspace service,
mounts source at `/workspaces/dms`, installs Node 22 for Bruno CLI, and
forwards the API port. The workspace Dockerfile pins Go 1.27.5, matching
`go.mod`; the production Dockerfile is updated to the same version. The
workspace runs unprivileged and receives no container-engine access.

Add a dedicated Bruno `devcontainer` environment so the existing `local`
environment continues to target kind. Run Bruno from the workspace with a
pinned `npx` package invocation rather than requiring a host installation.

### CI deployment smoke

Preserve the current chart lint/render and server-side validation. Then build
the API image, load it into the existing kind v1.37.0 cluster, install the
existing `values-kind.yaml` profile with its detected node IP, wait for the
API/MinIO/Keycloak and bucket initialization, and use port-forwarding to
check `/healthz` and the expected 401 for unauthenticated `/documents`.

### Documentation and cleanup

README starts with the recommended Dev Container/Compose workflow, documents
Go and Bruno commands and local-only credentials, and explains how to stop
services while preserving or deleting MongoDB/MinIO volumes. The existing
kind instructions remain available as optional host-side deployment
validation and are explicitly distinguished from the everyday local
workflow.

## Project Structure

```text
.devcontainer/
  Dockerfile                 # Go 1.27.5 workspace image
  devcontainer.json          # Compose-backed VS Code entry point
compose.yaml                 # Workspace and local dependency services
bruno/collection/environments/devcontainer.bru
Dockerfile                   # Production build on matching Go version
.github/workflows/ci.yml     # Ephemeral kind deploy and API smoke
README.md                    # Onboarding, commands, cleanup, workflow choice
specs/007-local-devcontainer/
  spec.md
  plan.md
  tasks.md
```

## Applicable Decisions

- [Architecture-knowledge ADR-0001](../../docs/architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md)
- [Architecture-knowledge ADR-0002](../../docs/architecture-knowledge/adr/ADR-0002-kubernetes-compute.md)
- [Architecture-knowledge ADR-0003](../../docs/architecture-knowledge/adr/ADR-0003-open-source-databases.md)
- [Architecture-knowledge ADR-0004](../../docs/architecture-knowledge/adr/ADR-0004-go-default-language.md)
- [Architecture-knowledge ADR-0005](../../docs/architecture-knowledge/adr/ADR-0005-minimize-dependencies.md)
- [DMS ADR-0008](../../docs/adr/ADR-0008-oidc-authentication.md)
- [DMS ADR-0011](../../docs/adr/ADR-0011-pluggable-object-storage-providers.md)
