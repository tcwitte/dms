package blobstore

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

func TestS3CompatibleBlobStore(t *testing.T) {
	endpoint, bucket := os.Getenv("S3_TEST_ENDPOINT"), os.Getenv("S3_TEST_BUCKET")
	if endpoint == "" || bucket == "" {
		t.Skip("set S3_TEST_ENDPOINT and S3_TEST_BUCKET to run the S3-compatible integration test")
	}
	region := os.Getenv("S3_TEST_REGION")
	if region == "" {
		region = "us-east-1"
	}
	store, err := New(context.Background(), Config{
		Provider:         "s3",
		Bucket:           bucket,
		Endpoint:         endpoint,
		Region:           region,
		S3ForcePathStyle: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("dms-integration-test/%d", time.Now().UnixNano())
	assertBlobOperations(t, store, key)
}

func TestAzuriteBlobStore(t *testing.T) {
	connectionString := os.Getenv("AZURITE_CONNECTION_STRING")
	if connectionString == "" {
		t.Skip("set AZURITE_CONNECTION_STRING to run the Azurite integration test")
	}
	ctx := context.Background()
	container := fmt.Sprintf("dms-test-%x", time.Now().UnixNano())
	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.CreateContainer(ctx, container, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := client.DeleteContainer(ctx, container, nil); err != nil {
			t.Errorf("delete integration-test container: %v", err)
		}
	})
	store, err := New(ctx, Config{
		Provider:              "azure",
		AzureContainer:        container,
		AzureConnectionString: connectionString,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertBlobOperations(t, store, "dms-integration-test/document/1")
}

func assertBlobOperations(t *testing.T, store interface {
	Put(string, []byte, string) error
	Get(string) ([]byte, string, error)
	Delete(string) error
}, key string) {
	t.Helper()
	const mediaType = "application/vnd.dms.integration"
	want := []byte("provider-neutral object storage test")
	if err := store.Put(key, want, mediaType); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Delete(key); err != nil {
			t.Errorf("clean up integration-test object: %v", err)
		}
	})
	got, gotMediaType, err := store.Get(key)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) || gotMediaType != mediaType {
		t.Fatalf("download = %q, %q; want %q, %q", got, gotMediaType, want, mediaType)
	}
	if err := store.Delete(key); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(key); err != nil {
		t.Fatalf("repeat delete: %v", err)
	}
}
