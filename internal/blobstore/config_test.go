package blobstore

import (
	"context"
	"strings"
	"testing"
)

func TestNewRejectsUnknownProvider(t *testing.T) {
	_, err := New(context.Background(), Config{Provider: "gcs"})
	if err == nil || !strings.Contains(err.Error(), "supported: s3, azure") {
		t.Fatalf("unknown provider error = %v", err)
	}
}

func TestNewAzureRequiresContainerAndAccountOrConnectionString(t *testing.T) {
	_, err := New(context.Background(), Config{Provider: "azure"})
	if err == nil || !strings.Contains(err.Error(), "container") {
		t.Fatalf("missing Azure container error = %v", err)
	}

	_, err = New(context.Background(), Config{Provider: "azure", AzureContainer: "documents"})
	if err == nil || !strings.Contains(err.Error(), "AZURE_STORAGE_ACCOUNT_URL") {
		t.Fatalf("missing Azure account URL error = %v", err)
	}
}

func TestFromEnvRetainsLegacyS3Configuration(t *testing.T) {
	t.Setenv("OBJECT_STORAGE_PROVIDER", "")
	t.Setenv("OBJECT_STORAGE_BUCKET", "")
	t.Setenv("OBJECT_STORAGE_ENDPOINT", "")
	t.Setenv("OBJECT_STORAGE_REGION", "")
	t.Setenv("OBJECT_STORAGE_S3_FORCE_PATH_STYLE", "")
	t.Setenv("S3_BUCKET", "legacy-bucket")
	t.Setenv("S3_ENDPOINT", "http://localhost:9000")
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_DEFAULT_REGION", "us-test-1")

	cfg, err := configFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bucket != "legacy-bucket" {
		t.Fatalf("bucket = %q, want legacy-bucket", cfg.Bucket)
	}
	if cfg.Endpoint != "http://localhost:9000" || cfg.Region != "us-test-1" || !cfg.S3ForcePathStyle {
		t.Fatalf("legacy S3 configuration = %#v", cfg)
	}
	store, err := FromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.(*s3BlobStore); !ok {
		t.Fatalf("provider adapter = %T, want S3", store)
	}
}

func TestFromEnvPrefersGenericS3Configuration(t *testing.T) {
	t.Setenv("OBJECT_STORAGE_PROVIDER", "s3")
	t.Setenv("OBJECT_STORAGE_BUCKET", "generic-bucket")
	t.Setenv("OBJECT_STORAGE_ENDPOINT", "http://generic:9000")
	t.Setenv("OBJECT_STORAGE_REGION", "eu-test-1")
	t.Setenv("OBJECT_STORAGE_S3_FORCE_PATH_STYLE", "false")
	t.Setenv("S3_BUCKET", "legacy-bucket")
	t.Setenv("S3_ENDPOINT", "http://legacy:9000")
	t.Setenv("AWS_REGION", "us-test-1")
	t.Setenv("AWS_DEFAULT_REGION", "us-test-2")

	cfg, err := configFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bucket != "generic-bucket" {
		t.Fatalf("bucket = %q, want generic-bucket", cfg.Bucket)
	}
	if cfg.Endpoint != "http://generic:9000" || cfg.Region != "eu-test-1" || cfg.S3ForcePathStyle {
		t.Fatalf("generic S3 configuration = %#v", cfg)
	}
	client, err := newS3Client(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	options := client.Options()
	if options.BaseEndpoint == nil || *options.BaseEndpoint != "http://generic:9000" {
		t.Fatalf("endpoint = %v, want http://generic:9000", options.BaseEndpoint)
	}
	if options.Region != "eu-test-1" || options.UsePathStyle {
		t.Fatalf("S3 options = region %q, path style %t", options.Region, options.UsePathStyle)
	}
}

func TestNewAzureUsesExplicitConnectionString(t *testing.T) {
	store, err := New(context.Background(), Config{
		Provider:              "azure",
		AzureContainer:        "documents",
		AzureConnectionString: "DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.(*azureBlobStore); !ok {
		t.Fatalf("provider adapter = %T, want Azure Blob", store)
	}
}

func TestNewAzureUsesDefaultCredentialConfiguration(t *testing.T) {
	store, err := New(context.Background(), Config{
		Provider:        "azure",
		AzureAccountURL: "https://example.blob.core.windows.net",
		AzureContainer:  "documents",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.(*azureBlobStore); !ok {
		t.Fatalf("provider adapter = %T, want Azure Blob", store)
	}
}

func TestFromEnvSelectsAzureWithGenericContainer(t *testing.T) {
	t.Setenv("OBJECT_STORAGE_PROVIDER", "azure")
	t.Setenv("OBJECT_STORAGE_BUCKET", "documents")
	t.Setenv("AZURE_STORAGE_CONTAINER", "")
	t.Setenv("OBJECT_STORAGE_CONTAINER", "")
	t.Setenv("AZURE_STORAGE_ACCOUNT_URL", "")
	t.Setenv("AZURE_STORAGE_CONNECTION_STRING", "DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;")
	store, err := FromEnv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	azureStore, ok := store.(*azureBlobStore)
	if !ok {
		t.Fatalf("provider adapter = %T, want Azure Blob", store)
	}
	if azureStore.container != "documents" {
		t.Fatalf("container = %q, want documents", azureStore.container)
	}
}
