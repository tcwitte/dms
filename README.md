# DMS

> **Status:** This is a GitHub Copilot experiment and has not been seriously used yet.

A Go document management API using MongoDB for metadata and an S3-compatible bucket for document binaries. The HTTP API is described in [`openapi.yaml`](openapi.yaml). It uses the Go standard library for HTTP, JSON, logging, and tests, with maintained MongoDB, AWS SDK, and OIDC libraries for integrations.

Cross-application architecture principles are recorded separately from
DMS-specific decisions: see
[`docs/architecture-knowledge/adr`](docs/architecture-knowledge/adr/README.md)
and [`docs/adr`](docs/adr/README.md). These shared principles are currently
stored in this repository as an interim arrangement and are not automatically
shared with other repositories.

## Spec-driven development

This repository uses GitHub Spec Kit for future, bounded feature work. The
project constitution in
[`.specify/memory/constitution.md`](.specify/memory/constitution.md) distills
accepted principles and links to their authoritative ADRs. Feature artifacts
belong under `specs/<feature>/`; consult
[`specs/README.md`](specs/README.md) for scope and ADR-reference guidance.
The constitution is already established from accepted ADRs; future feature
work starts with `/speckit-specify`, not a fresh `/speckit-constitution` run.
Do not treat the non-binding
[`enterprise capability opportunity backlog`](docs/enterprise-capability-opportunities.md)
as approved requirements.

The repository already includes Spec Kit's generated Copilot skills and
templates. The Specify CLI requires Python 3.11+ and `uv`; use the
[official existing-project adoption guide](https://github.github.io/spec-kit/how-to/existing-projects.html)
for a fresh setup or when updating the integration. Re-running
`specify init --here --force --integration copilot` may replace managed files:
review its diff and preserve the checked-in constitution and Copilot guidance.

## Run locally with kind

Requirements: Docker Desktop, kind, kubectl, and Helm 3. The checked-in cluster configuration pins Kubernetes `v1.37.0`, publishes the API and Keycloak NodePorts on localhost, and uses an ephemeral kind node for MongoDB and MinIO PVCs. Create the cluster and load a local API image:

```sh
kind create cluster --config ./kind/cluster.yaml
docker build -t dms:local .
kind load docker-image dms:local --name dms
NODE_IP="$(docker inspect --format='{{(index .NetworkSettings.Networks "kind").IPAddress}}' dms-control-plane)"
helm upgrade --install dms ./charts/dms \
  -f ./charts/dms/values-kind.yaml \
  --set image.tag=local \
  --set-string "local.keycloak.podAccessIP=${NODE_IP}"
kubectl rollout status deployment/dms --timeout=5m
kubectl wait --for=condition=complete job/dms-minio-bucket --timeout=5m
```

The local profile installs MongoDB, MinIO with a `dms` bucket, and Keycloak with a development-only `dms` realm. MongoDB and MinIO use the kind cluster's default StorageClass; their data remains on the kind node and is discarded when the cluster is deleted. The API is exposed at `http://localhost:30080` and Keycloak at `http://dms.localhost:30081`. The API pod maps `dms.localhost` to the kind control-plane node IP so it can reach Keycloak's NodePort; on macOS, `*.localhost` resolves to loopback, and kind maps that port to the same service. This keeps the OIDC issuer identical for Keycloak discovery, issued JWTs, the API, and Bruno.

Import `bruno/collection` into Bruno and select the `local` environment. Run **Get access token** first. The local Keycloak user is `dms-user` / `dms-password`; the client ID is `dms-bruno`. These fixed credentials and the Keycloak admin password in `values.yaml` are for local development only. Do not expose or reuse them outside a development cluster.

Delete the local cluster and all its data with:

```sh
kind delete cluster --name dms
```

To run pruning immediately rather than wait for the schedule:

```sh
kubectl create job --from=cronjob/dms-prune "dms-prune-manual-$(date +%s)"
```

Remove the Helm release with `helm uninstall dms`. Helm retains the MongoDB and MinIO PVCs; delete the PVCs explicitly if you also want to remove local data.

## API behavior

- `POST /documents` accepts multipart fields `author`, `name`, `retention_days`, and `file`; it creates the document and its first immutable revision.
- `PUT /documents/{id}/binary` replaces the binary. Send the bytes as the request body and the current ETag in `If-Match`.
- `PUT /documents/{id}/metadata` accepts exactly one JSON field (`author` or `name`) and requires the current `If-Match`.
- `GET /documents`, `GET /documents/{id}`, `GET /documents/{id}/binary`, `GET /documents/{id}/versions`, and version-specific metadata/binary GETs expose active documents and immutable revision history.
- List filters are exact `author` and `name`, RFC3339 inclusive `created_from`, `created_to`, `updated_from`, `updated_to`, and `limit` / `offset`.
- `DELETE /documents/{id}` requires the current ETag and soft-deletes the document. It disappears from normal reads immediately; history remains until pruning.
- All API routes except `/healthz` require a bearer JWT. ETags are quoted numeric revisions (`"1"`, `"2"`); stale preconditions return 412. Mutation calls must provide the current exact ETag.

Initial upload requires a positive retention duration in days. An active document becomes prune-eligible when its latest binary upload plus that duration has elapsed. Uploading a new binary restarts that clock; metadata updates do not. Soft-deleted documents are immediately eligible. The Kubernetes deployment permanently removes eligible metadata and objects with its scheduled prune job:

The Helm chart runs `dms prune` from a Kubernetes CronJob every night at 02:00 UTC. It uses the same image and backend credentials as the API, forbids concurrent runs, and retries failed jobs a bounded number of times. The schedule, time zone, retry limit, deadline, and history limits are configurable. The prune command is not exposed as an API endpoint. Once claimed, an eligible document stays hidden from normal reads and lists until pruning completes, including after a worker's lease expires. A retry may replace an expired claim token and continue deleting remaining objects; a failed worker never clears a claim and cannot release or delete under a newer worker's token. Re-running after partial failure is safe: object keys are immutable and S3 delete operations are idempotent.

MongoDB and S3 do not share a transaction. The service uploads immutable objects before committing a MongoDB revision and attempts to remove the uploaded object if the conditional metadata update fails. Pruning deletes objects before metadata, so failures retain metadata for retry. Monitor prune errors and ensure backups/retention policies are configured for the deployment.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGO_DATABASE` | `dms` | Database name |
| `S3_ENDPOINT` | SDK default | Optional S3-compatible endpoint |
| `S3_BUCKET` | `dms` | Bucket name |
| AWS SDK credentials / `AWS_REGION` | SDK defaults | Credentials and region |
| `OIDC_ISSUER` | required | OIDC issuer URL |
| `OIDC_AUDIENCE` | required | Expected JWT audience |
| `MAX_UPLOAD_BYTES` | `33554432` | Maximum binary upload size |

## Kubernetes deployment

The Helm chart is in [`charts/dms`](charts/dms). `values-kind.yaml` enables the local MongoDB, MinIO, and Keycloak dependencies and uses NodePort for the API. `values-production.yaml` is an example production overlay: it expects an existing Secret named `dms-production-credentials` with a `mongo-uri` key and optionally `aws-access-key-id` / `aws-secret-access-key` keys. AWS credentials may instead come from the cluster's workload identity. It leaves local dependencies disabled and enables an Ingress with a TLS Secret; configure the issuer, host, ingress class, TLS secret, S3 settings, and resources for your environment. Never put production credentials in Helm values.

The chart's local credentials Secret is generated only when `credentials.create` is enabled. The local profile uses a pinned Bitnami legacy MinIO image for development; it is not intended for production. Local credentials and the fixed passwords are also development-only and must not be used in a production release.

## License

This project is distributed under the BSD 2-Clause License. See [LICENSE](LICENSE).

## Tests and build

```sh
go test ./...
go build ./cmd/dms
```
