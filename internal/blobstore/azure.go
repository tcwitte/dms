package blobstore

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blob"
)

type azureBlobStore struct {
	client    *azblob.Client
	container string
}

func newAzureBlobStore(cfg Config) (*azureBlobStore, error) {
	if cfg.AzureContainer == "" {
		return nil, fmt.Errorf("Azure Blob container is required")
	}
	var (
		client *azblob.Client
		err    error
	)
	if cfg.AzureConnectionString != "" {
		client, err = azblob.NewClientFromConnectionString(cfg.AzureConnectionString, nil)
	} else {
		if cfg.AzureAccountURL == "" {
			return nil, fmt.Errorf("AZURE_STORAGE_ACCOUNT_URL is required when AZURE_STORAGE_CONNECTION_STRING is unset")
		}
		credential, credentialErr := azidentity.NewDefaultAzureCredential(nil)
		if credentialErr != nil {
			return nil, fmt.Errorf("configure Azure default credential: %w", credentialErr)
		}
		client, err = azblob.NewClient(cfg.AzureAccountURL, credential, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("configure Azure Blob client: %w", err)
	}
	return &azureBlobStore{client: client, container: cfg.AzureContainer}, nil
}

func (s *azureBlobStore) Put(key string, data []byte, mediaType string) error {
	_, err := s.client.UploadBuffer(context.Background(), s.container, key, data, &azblob.UploadBufferOptions{
		HTTPHeaders: &blob.HTTPHeaders{BlobContentType: &mediaType},
	})
	return err
}

func (s *azureBlobStore) Get(key string) ([]byte, string, error) {
	response, err := s.client.DownloadStream(context.Background(), s.container, key, nil)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, "", err
	}
	mediaType := "application/octet-stream"
	if response.ContentType != nil && *response.ContentType != "" {
		mediaType = *response.ContentType
	}
	return data, mediaType, nil
}

func (s *azureBlobStore) Delete(key string) error {
	_, err := s.client.DeleteBlob(context.Background(), s.container, key, nil)
	if err == nil {
		return nil
	}
	var responseErr *azcore.ResponseError
	if errors.As(err, &responseErr) && responseErr.ErrorCode == "BlobNotFound" {
		return nil
	}
	return err
}
