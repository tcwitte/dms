# Tasks: Local Dev Container workflow

**Input**: [spec.md](./spec.md), [plan.md](./plan.md)

## Phase 1: Local workspace and services

- [x] T001 Create the Compose workspace, MongoDB, MinIO/bucket, and Keycloak services with startup gates and named data volumes.
- [x] T002 Add the unprivileged Go 1.27.5 Dev Container image and VS Code configuration with Node 22 for Bruno.
- [x] T003 Add a Bruno environment for the Dev Container without changing the existing kind environment.

## Phase 2: Onboarding and CI deployment validation

- [x] T004 Align the production Go build image with `go.mod` and document the recommended local workflow, commands, cleanup, prerequisites, and optional host-side kind path.
- [x] T005 Extend CI to deploy the chart to kind v1.37.0 and smoke-check API health and OIDC-protected behavior.

## Phase 3: Verification

- [x] T006 Validate Compose and Dev Container configuration, run supported local Go/Bruno checks, and run CI-relevant Helm/deployment checks where the environment permits.
- [x] T007 Check documentation and feature artifacts against the approved scope and applicable ADRs.

## Validation notes

- `docker compose config --quiet` passed. The Dev Container CLI built and
  started the Compose project; Go 1.27.5 and Node 22 were verified inside the
  workspace container.
- `go test ./...`, `go vet ./...`, `go build ./cmd/dms`, and the production
  Docker image build passed.
- Bruno CLI 4.4.0 ran the complete `devcontainer` collection successfully
  (9/9 requests and tests passed).
- Helm lint passed for the default, kind, production, Azure, and Azurite
  profiles. A disposable local kind v1.37.0 cluster deployed the chart and
  passed `/healthz` plus the unauthenticated `/documents` 401 check; the
  disposable cluster was removed after the check.
- No GitHub-hosted CI run was started. The existing local `dms` kind cluster
  was left untouched.
