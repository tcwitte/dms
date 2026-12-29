# Retrospective Baseline Tasks: Helm and Kubernetes deployment

**Input**: [spec.md](./spec.md) and current repository evidence.

> Task IDs are retrospective traceability labels only. They do not claim
> original implementation order, dependencies, owners, or completion dates.
> `[x]` means current repository evidence supports the item.

## Current implementation represented by this baseline

- [x] T001 [US1] Package the API Deployment and Service in `charts/dms`.
- [x] T002 [US1] Provide kind values for local MongoDB, MinIO, Keycloak, and NodePort access.
- [x] T003 [US2] Provide production example values with local dependencies disabled, external configuration, credentials Secret reference, and ingress/TLS.
- [x] T004 [US1] Configure the API container's environment, probes, and resources in the Deployment.
- [x] T005 [US1] Provide local kind startup, API access, and cleanup instructions in `README.md`.
- [x] T006 [US2] Document production configuration and operator-started pruning in `README.md`.
- [x] T007 [US2] Configure the CronJob's schedule, time zone, concurrency, retries, deadlines, and history limits.

## Existing verification evidence

- [x] T008 [US1] Helm lint passed for the default chart and kind overlay during this reconstruction.
- [x] T009 [US2] Helm lint passed for the production overlay during this reconstruction.
- [x] T010 [US1] `.github/workflows/ci.yml` defines rendering and kind server-side validation of the kind profile.
- [x] T011 [US2] `.github/workflows/ci.yml` defines rendering and kind server-side validation of the production profile.
- [ ] T012 No live kind cluster/server-side validation was run during this retrospective documentation task; that validation is configured in CI but was not executed here.

The deployment commit visible in this checkout is `bf06cbe` (“Add kind Kubernetes deployment”). Its existence does not establish a feature priority or original task sequence.

## Requirement traceability

| Requirement / criterion | Evidence task IDs |
|---|---|
| FR-001 | T001 |
| FR-002 | T002, T005 |
| FR-003, FR-006 | T003 |
| FR-004 | T001, T004 |
| FR-005 | T007 |
| SC-001 | T008, T009 |
| SC-002 | T008, T010 |
| SC-003 | T009, T011 |
| SC-004 | T007 |
