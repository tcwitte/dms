# Tasks: Pluggable object storage providers

**Input**: [spec.md](./spec.md), [plan.md](./plan.md)

## Phase 1: Provider-neutral application boundary

- [x] T001 [US1] Keep the `BlobStore` port provider-neutral in `internal/dms/types.go`.
- [x] T002 [US1] Move the S3 adapter out of `internal/dms` into `internal/blobstore/s3.go` without changing object semantics.
- [x] T003 [US1] Rename service storage operation log events from S3-specific names to provider-neutral names in `internal/dms/service.go`.

## Phase 2: Provider selection and Azure adapter

- [x] T004 [US1] Add explicit provider configuration and the shared S3/Azure factory in `internal/blobstore/config.go`.
- [x] T005 [US1] Support generic S3 endpoint/bucket/region/path-style settings and legacy S3 environment variables in `internal/blobstore`.
- [x] T006 [US2] Implement Azure Blob upload/download/delete and content-type handling in `internal/blobstore/azure.go`.
- [x] T007 [US2] Use Azure default credentials including workload identity, with explicit Secret-backed connection-string support.
- [x] T008 [US2] Treat missing Azure blobs as successful deletes and return clear errors for invalid provider configuration.
- [x] T009 Use the shared factory for both API and prune startup in `cmd/dms/main.go`.
- [x] T010 [US2] Add the maintained Azure Blob and identity SDK modules to `go.mod` and `go.sum`.

## Phase 3: Kubernetes configuration and local profiles

- [x] T011 [US3] Replace S3-specific Helm values with provider-neutral settings while keeping legacy runtime environment compatibility.
- [x] T012 [US3] Add optional provider credential Secret-key references without embedding production credentials.
- [x] T013 [US3] Add service-account name/create/annotations and pod labels/annotations to API and prune workloads.
- [x] T014 [US3] Retain MinIO in the default kind profile and conditionally render it only when its profile is enabled.
- [x] T015 [US3] Add an opt-in Azurite deployment/service and values overlay that disables MinIO.
- [x] T016 [US3] Add Azurite connection-string handling to local development Secret configuration.

## Phase 4: Verification and documentation

- [x] T017 Add provider configuration tests for defaults, explicit provider selection, legacy S3 names, and invalid settings.
- [x] T018 [US1] Add environment-gated S3-compatible endpoint integration coverage.
- [x] T019 [US2] Add environment-gated Azurite integration coverage for bytes, media type, and repeat deletion.
- [x] T020 [US3] Lint and render default, kind, production, Azure identity, and Azurite Helm profiles.
- [x] T021 Update README configuration and Kubernetes identity guidance, including no automatic provider migration.
- [x] T022 Update constitution and ADR index for accepted ADR-0011.
- [x] T023 [US3] Mark the prior deployment baseline as a reconstruction snapshot and cross-link feature 006 without changing its historical claims.
- [x] T024 Run `go test -race ./...`, `go vet ./...`, build, ADR checks, Spec Kit checks, and whitespace/link validation.

## Requirement traceability

| Requirement / criterion | Task IDs |
|---|---|
| FR-001 | T001, T002, T003 |
| FR-002 | T004, T006, T009 |
| FR-003 | T005, T011 |
| FR-004 | T007, T012, T013 |
| FR-005 | T002, T006, T008, T019 |
| FR-006 | T004, T008, T009, T017 |
| FR-007 | T005, T011 |
| FR-008 | T013 |
| FR-009 | T014, T015, T018, T019, T020 |
| FR-010 | T012, T016 |
| FR-011 | T021, T023 |
| SC-001 | T017, T018, T019 |
| SC-002 | T004, T008, T009, T017 |
| SC-003 | T020 |
| SC-004 | T012, T013, T016, T020 |
| SC-005 | T014, T020 |

## Validation notes

- `go test -race ./...` passed with `AZURITE_CONNECTION_STRING` set; the
  Azurite CRUD/content-type/repeated-delete integration test ran.
- S3 adapter configuration and request-mapping tests passed. The optional
  live S3-compatible endpoint test was skipped because no `S3_TEST_ENDPOINT`
  and `S3_TEST_BUCKET` were configured.
- The MongoDB integration test remains environment-gated; no
  `MONGO_TEST_URI` was configured.
- `go vet ./...`, `go build ./cmd/dms`, ADR checks, Spec Kit prerequisite
  checks, local-link/traceability checks, and `git diff --check` passed.
- Helm lint and render checks passed for the default, kind, production,
  Azure workload identity, and Azurite profiles. No live Kubernetes cluster,
  Azure account, or STACKIT endpoint was used.
