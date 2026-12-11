# DMS

A Go document management API using MongoDB for metadata and an S3-compatible bucket for document binaries. The HTTP API is described in [`openapi.yaml`](openapi.yaml). It uses the Go standard library for HTTP, JSON, logging, and tests, with maintained MongoDB, AWS SDK, and OIDC libraries for integrations.

## Run locally

Requirements: Go 1.23+ and Docker Compose.

```sh
docker compose up --build
```

Compose starts MongoDB, LocalStack S3 (with the `dms` bucket), a development-only OIDC issuer, and the API. Local-only test credentials are `dms-user` / `dms-password`; the Bruno client ID is `dms-bruno`. Do not expose or reuse these credentials outside local development. API: `http://localhost:8080`; LocalStack endpoint: `http://localhost:4566`; development OIDC provider: `http://localhost:8081`.

Import `bruno/collection` into Bruno and choose its `local` environment. Run **Get access token** first. Bruno obtains a short-lived access token from the local development OIDC provider; the API validates its signature and issuer/audience using OIDC discovery and JWKS. This minimal provider and its fixed local credentials are for development only.

## API behavior

- `POST /documents` accepts multipart fields `author`, `name`, `retention_days`, and `file`; it creates the document and its first immutable revision.
- `PUT /documents/{id}/binary` replaces the binary. Send the bytes as the request body and the current ETag in `If-Match`.
- `PUT /documents/{id}/metadata` accepts exactly one JSON field (`author` or `name`) and requires the current `If-Match`.
- `GET /documents`, `GET /documents/{id}`, `GET /documents/{id}/binary`, `GET /documents/{id}/versions`, and version-specific metadata/binary GETs expose active documents and immutable revision history.
- List filters are exact `author` and `name`, RFC3339 inclusive `created_from`, `created_to`, `updated_from`, `updated_to`, and `limit` / `offset`.
- `DELETE /documents/{id}` requires the current ETag and soft-deletes the document. It disappears from normal reads immediately; history remains until pruning.
- All API routes except `/healthz` require a bearer JWT. ETags are quoted numeric revisions (`"1"`, `"2"`); stale preconditions return 412. Mutation calls must provide the current exact ETag.

Initial upload requires a positive retention duration in days. An active document becomes prune-eligible when its latest binary upload plus that duration has elapsed. Uploading a new binary restarts that clock; metadata updates do not. Soft-deleted documents are immediately eligible. To permanently remove eligible metadata and objects, run:

```sh
docker compose run --rm dms prune
```

The prune command is intended for an operator-scheduled job; it is not exposed as an API endpoint. Once claimed, an eligible document stays hidden from normal reads and lists until pruning completes, including after a worker's lease expires. A retry may replace an expired claim token and continue deleting remaining objects; a failed worker never clears a claim and cannot release or delete under a newer worker's token. Re-running after partial failure is safe: object keys are immutable and S3 delete operations are idempotent.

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

## Tests and build

```sh
go test ./...
go build ./cmd/dms
```
