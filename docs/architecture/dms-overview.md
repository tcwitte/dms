# DMS architecture overview

This overview shows the current DMS runtime and the landing-zone choices
exposed by the application and Helm chart. It is an implementation guide, not
a production certification or a promise that every combination has been
validated.

## Runtime and trust boundaries

```mermaid
flowchart LR
  client[API client]
  idp[Identity provider]
  ingress[Optional Ingress<br/>TLS]
  svc[Kubernetes Service]
  api[DMS API]
  mongo[(MongoDB)]
  port[Provider-neutral<br/>BlobStore port]
  s3[S3-compatible adapter]
  azure[Azure Blob adapter]
  store[(Selected object store)]
  prune[Kubernetes CronJob<br/>dms prune]

  client -->|OIDC authentication| ingress
  ingress -->|when enabled| svc
  client -->|direct or NodePort path| svc
  svc --> api
  api -.->|identity integration| idp
  api -->|metadata and revisions| mongo
  api -->|binary operations| port
  prune -->|metadata and claims| mongo
  prune -->|object deletion| port
  port -->|one selected adapter| s3
  port -->|one selected adapter| azure
  s3 -->|workload identity / credentials| store
  azure -->|workload identity / credentials| store
```

The API validates bearer JWTs using OIDC discovery and published signing keys,
checking the configured issuer and audience. `/healthz` is the unauthenticated
exception; DMS currently does not apply per-user document authorization.
Token issuance is outside DMS. The client-to-provider token flow is intentionally
not tied to a specific OAuth grant or identity provider.

Application authentication is separate from backend access. The bearer token
authenticates a caller to the DMS API. The S3 or Azure SDK credential source
authorizes the API and prune workloads to access the selected object store;
MongoDB access is configured separately with its connection URI. Helm
service-account annotations and pod labels enable identity integration but do
not grant cloud permissions.

The chart supports an optional Ingress with TLS; its local kind profile exposes
the API with NodePort. The service and external routing details depend on the
landing zone. OIDC discovery and key retrieval require network reachability
from the DMS workload to the configured issuer.

## Landing-zone options

```mermaid
flowchart TB
  subgraph landingZone[Organization landing zone]
    cluster[Kubernetes cluster<br/>required application compute]
    dms[DMS Helm release<br/>API Deployment and prune CronJob]
    database[MongoDB<br/>local chart or compatible service]
    objectStore[Object storage<br/>S3-compatible or Azure Blob]
    apiIdentity[API access<br/>OIDC authentication]
    backendIdentity[Storage access<br/>workload identity / credentials]
    exposure[Network exposure<br/>ClusterIP, optional Ingress and TLS]

    cluster --> dms
    dms --> database
    dms --> objectStore
    dms --> apiIdentity
    dms --> backendIdentity
    dms --> exposure
  end
```

The dimensions below are configurable options, not pre-certified landing-zone
profiles. Configure one object-storage provider per installation; selecting a
different provider does not migrate existing objects.

| Dimension | Implemented/configurable choices | Evidence and validation status |
|---|---|---|
| Compute | Kubernetes is the application compute contract; the Helm chart runs the API and prune CronJob. | Helm deployment and an ephemeral kind deployment are documented for local/CI validation. kind is a verification environment, not a production requirement. |
| Metadata | MongoDB is configured by URI and database name. A local MongoDB profile is available; an external MongoDB service can be used when it preserves the standard behavior DMS uses. | Local Compose/kind configurations are provided. No managed MongoDB service is certified here. |
| Object storage | S3-compatible storage, including AWS S3 and configurable compatible endpoints such as MinIO; or native Azure Blob Storage. | S3-compatible and Azure adapters are implemented. MinIO and Azurite support local profiles/tests. STACKIT compatibility is an API-level expectation, not live-tested. Azure workload identity is configurable but has not been live-verified against Azure here. |
| API authentication | Any configured OIDC issuer compatible with discovery and signing-key validation; DMS requires an expected audience. | The verifier and local Keycloak profile are implemented. Production identity-provider configurations are not individually validated. |
| Backend credentials | S3 uses the AWS SDK credential chain. Azure uses the Azure default credential chain or an explicit Secret-backed connection string. | Chart hooks and credential paths are implemented. Cloud-side workload identity setup and permission grants remain landing-zone responsibilities; development credentials are not production credentials. |
| Network exposure | Kubernetes Service, optional chart Ingress with TLS settings, and NodePort in the local kind profile. | The chart configuration exists. Exposure, ingress-controller behavior, firewall rules, and network policies must be validated in each target environment. |

“Implemented” describes code or chart support; “validated” refers only to the
specific local or CI paths documented above. Neither status means a landing
zone is production-certified.

## Architecture decisions and implementation references

- [Cross-application landing-zone neutrality](../architecture-knowledge/adr/ADR-0001-landing-zone-neutrality.md), [Kubernetes compute](../architecture-knowledge/adr/ADR-0002-kubernetes-compute.md), and [standard database behavior](../architecture-knowledge/adr/ADR-0003-open-source-databases.md).
- [DMS HTTP API](../adr/ADR-0007-openapi-http-api.md), [OIDC authentication](../adr/ADR-0008-oidc-authentication.md), and [pluggable object storage](../adr/ADR-0011-pluggable-object-storage-providers.md).
- Implementation evidence: [OIDC verifier](../../internal/dms/oidc.go), [storage port](../../internal/dms/types.go), [provider selection](../../internal/blobstore/config.go), [S3-compatible adapter](../../internal/blobstore/s3.go), [Azure adapter](../../internal/blobstore/azure.go), and [Helm chart values](../../charts/dms/values.yaml).
