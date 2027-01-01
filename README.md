# DMS

> **Status:** This is a GitHub Copilot experiment and has not been seriously used yet.

A Go document management API using MongoDB for metadata and pluggable object storage for document binaries. The HTTP API is described in [`openapi.yaml`](openapi.yaml). It uses the Go standard library for HTTP, JSON, logging, and tests, with maintained MongoDB, AWS, Azure Blob, Azure identity, and OIDC libraries for integrations.

Cross-application architecture principles are recorded separately from
DMS-specific decisions: see
[`docs/architecture-knowledge/adr`](docs/architecture-knowledge/adr/README.md)
and [`docs/adr`](docs/adr/README.md). These shared principles are currently
stored in this repository as an interim arrangement and are not automatically
shared with other repositories.

For the implemented runtime, landing-zone options, and validation status, see
the [DMS architecture overview](docs/architecture/dms-overview.md).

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

The approved provider expansion is documented in
[feature 006](specs/006-pluggable-object-storage/spec.md) and
[DMS ADR-0011](docs/adr/ADR-0011-pluggable-object-storage-providers.md).
The older deployment baseline is a retrospective snapshot; it is not the
current complete provider contract.

## Local development with Compose (recommended)

The recommended daily workflow is Docker Compose inside the VS Code Dev
Container. The workspace image supplies Go 1.27.5 and Node 22; Compose starts
MongoDB, MinIO, and Keycloak with the checked-in development realm. You do not
need Go, Node, kind, kubectl, or Helm installed on the host.

Prerequisites are Docker Desktop with the Compose v2 plugin, VS Code, and the
Dev Containers extension. Open this repository in VS Code and choose
**Dev Containers: Reopen in Container**. Compose starts the dependencies and
the workspace. The workspace does not receive the host Docker socket and does
not run Docker-in-Docker or in privileged mode.

In the Dev Container terminal, run the API:

```sh
go run ./cmd/dms
```

In another Dev Container terminal, run Go checks or the Bruno collection:

```sh
go test ./...
go vet ./...
go build ./cmd/dms
cd bruno/collection
npx --yes @usebruno/cli@4.4.0 run -r --env devcontainer
```

The `devcontainer` Bruno environment targets the API at `localhost:8080` and
the local Keycloak issuer at `dms.localhost:8081`. The API port is forwarded
by the Dev Container; the MinIO console is available at `http://localhost:9001`.
The imported realm's `dms-user` / `dms-password` and the Compose MinIO and
Keycloak admin credentials are development-only. Do not reuse them outside
local development.

Closing the Dev Container stops its Compose services. From a host terminal in
the repository, `docker compose down` stops and removes the containers while
preserving MongoDB and MinIO data volumes. Use `docker compose down --volumes`
only when you also want to delete that local data.

Compose provides representative API integration with the project's local
dependencies, but it does not emulate Kubernetes. CI deploys the Helm chart to
an ephemeral kind cluster for Kubernetes validation; no persistent test
environment is required. The optional local kind workflow below runs on the
host, outside the Dev Container.

## Optional local kind deployment

This path validates the Kubernetes deployment rather than serving as the
everyday local API workflow. Run it on the host with Docker Desktop, kind,
kubectl, and Helm 3; do not install or run kind inside the Dev Container.

The checked-in cluster configuration pins Kubernetes `v1.37.0`, publishes the API and Keycloak NodePorts on localhost, and uses an ephemeral kind node for MongoDB and MinIO PVCs. Create the cluster and load a local API image:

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

The default local profile installs MongoDB, MinIO with a `dms` bucket, and Keycloak with a development-only `dms` realm. MongoDB and MinIO use the kind cluster's default StorageClass; their data remains on the kind node and is discarded when the cluster is deleted. The API is exposed at `http://localhost:30080` and Keycloak at `http://dms.localhost:30081`. The API pod maps `dms.localhost` to the kind control-plane node IP so it can reach Keycloak's NodePort; on macOS, `*.localhost` resolves to loopback, and kind maps that port to the same service. This keeps the OIDC issuer identical for Keycloak discovery, issued JWTs, the API, and Bruno.

To use the opt-in Azurite profile instead of MinIO, apply `values-azurite.yaml`
in place of `values-kind.yaml` and wait for its local container setup:

```sh
helm upgrade --install dms ./charts/dms \
  -f ./charts/dms/values-azurite.yaml \
  --set image.tag=local \
  --set-string "local.keycloak.podAccessIP=${NODE_IP}"
kubectl rollout status deployment/dms --timeout=5m
kubectl wait --for=condition=complete job/dms-azurite-container --timeout=5m
```

Azurite and its well-known development key are for local testing only. The
profile does not represent Azure identity or production permissions.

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

The Helm chart runs `dms prune` from a Kubernetes CronJob every night at 02:00 UTC. It uses the same image and backend credentials as the API, forbids concurrent runs, and retries failed jobs a bounded number of times. The schedule, time zone, retry limit, deadline, and history limits are configurable. The prune command is not exposed as an API endpoint. Once claimed, an eligible document stays hidden from normal reads and lists until pruning completes, including after a worker's lease expires. A retry may replace an expired claim token and continue deleting remaining objects; a failed worker never clears a claim and cannot release or delete under a newer worker's token. Re-running after partial failure is safe: object keys are immutable and both supported adapters make deletion safe to repeat.

MongoDB and object storage do not share a transaction. The service uploads immutable objects before committing a MongoDB revision and attempts to remove the uploaded object if the conditional metadata update fails. Pruning deletes objects before metadata, so failures retain metadata for retry. Monitor prune errors and ensure backups/retention policies are configured for the deployment.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGO_DATABASE` | `dms` | Database name |
| `OBJECT_STORAGE_PROVIDER` | `s3` | Adapter selection: `s3` or `azure`; invalid values fail startup |
| `OBJECT_STORAGE_BUCKET` | `dms` | S3 bucket; also the Azure container fallback |
| `OBJECT_STORAGE_ENDPOINT` | SDK default | Optional S3-compatible endpoint |
| `OBJECT_STORAGE_REGION` | `us-east-1` | S3 signing region |
| `OBJECT_STORAGE_S3_FORCE_PATH_STYLE` | `true` | S3-compatible path-style addressing |
| AWS SDK credential chain | SDK defaults | S3-compatible credentials, including configured workload identity |
| `AZURE_STORAGE_ACCOUNT_URL` | required for Azure identity auth | Azure Blob account service URL |
| `AZURE_STORAGE_CONTAINER` | `OBJECT_STORAGE_BUCKET` | Azure Blob container |
| `AZURE_STORAGE_CONNECTION_STRING` | unset | Explicit Secret-backed Azure connection string; useful for Azurite |
| Legacy `S3_ENDPOINT`, `S3_BUCKET`, `AWS_REGION`, `AWS_DEFAULT_REGION` | — | Retained for existing S3 deployments when generic values are unset |
| Azure default credential chain | SDK defaults | Supports configured Azure workload identity and other SDK credential sources |
| `OIDC_ISSUER` | required | OIDC issuer URL |
| `OIDC_AUDIENCE` | required | Expected JWT audience |
| `MAX_UPLOAD_BYTES` | `33554432` | Maximum binary upload size |

## Kubernetes deployment

The Helm chart is in [`charts/dms`](charts/dms). `values-kind.yaml` enables the local MongoDB, MinIO, and Keycloak dependencies and uses NodePort for the API. `values-production.yaml` is an S3-compatible example: it expects an existing Secret named `dms-production-credentials` with a `mongo-uri` key and optionally `aws-access-key-id` / `aws-secret-access-key` keys. AWS credentials may instead come from the cluster's credential chain. It leaves local dependencies disabled and enables an Ingress with a TLS Secret; configure the issuer, host, ingress class, TLS secret, object-storage settings, and resources for your environment.

STACKIT uses the same S3-compatible provider selection: set
`objectStorage.provider: s3`, and configure `objectStorage.endpoint`,
`objectStorage.bucket`, `objectStorage.region`, and
`objectStorage.s3.forcePathStyle` to match the STACKIT service details. Put its
access and secret keys in the pre-created credentials Secret referenced by
`credentials.secretName`; do not commit them in values. The adapter is
S3-compatible by design, but live STACKIT access has not been tested here.

For Azure workload identity, overlay
[`values-azure.yaml`](charts/dms/values-azure.yaml) on the production values:

```sh
helm upgrade --install dms ./charts/dms \
  -f ./charts/dms/values-production.yaml \
  -f ./charts/dms/values-azure.yaml
```

Replace the example account URL and service-account client ID. The chart
applies the `azure.workload.identity/client-id` service-account annotation and
`azure.workload.identity/use: "true"` pod label to both API and prune pods.
Configure the cluster's workload identity integration and grant the identity
the required Blob data permissions separately. For a Secret-backed fallback,
add the key named by `credentials.azureConnectionStringKey` to the pre-created
credentials Secret. Do not put that connection string in Helm values.

The chart exposes `serviceAccount.create`, `serviceAccount.name`,
`serviceAccount.annotations`, `podLabels`, and `podAnnotations`. These are
identity integration hooks, not cloud-side permission provisioning. The app
uses the explicitly selected provider for API and prune; switching providers
does not copy existing objects. Keep the original store available or plan a
separate object migration before changing an existing deployment.

The chart's local credentials Secret is generated only when `credentials.create` is enabled. The local profile uses a pinned Bitnami legacy MinIO image for development; it is not intended for production. Local credentials and fixed passwords, including the public Azurite development key, must not be used in a production release.

The optional adapter integration checks can be run with
`AZURITE_CONNECTION_STRING` for Azurite and with `S3_TEST_ENDPOINT`,
`S3_TEST_BUCKET`, and optionally `S3_TEST_REGION` for an S3-compatible test
bucket. The S3 test uses the AWS SDK credential chain. No live Azure or
STACKIT credentials are required by the normal test suite; STACKIT endpoint
compatibility is not a claim of live-service verification.

For a local Azurite test without Docker, start the emulator in one terminal:

```sh
npx --yes azurite@3.34.0 --blobHost 127.0.0.1 --blobPort 10000 \
  --inMemoryPersistence --skipApiVersionCheck --disableTelemetry
```

Then run the integration test in another terminal:

```sh
AZURITE_CONNECTION_STRING='DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;' \
  go test ./internal/blobstore -run TestAzuriteBlobStore -v
```

The local Azurite chart profile enables `--skipApiVersionCheck` because the
selected Azure SDK may send a newer Storage API version than the pinned
emulator implements; this only disables Azurite's version-header rejection
and does not change application requests.

## License

This project is distributed under the BSD 2-Clause License. See [LICENSE](LICENSE).

## Tests and build

```sh
go test ./...
go build ./cmd/dms
```
