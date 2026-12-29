package blobstore

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/tcwitte/dms/internal/dms"
)

type Config struct {
	Provider              string
	Bucket                string
	Endpoint              string
	Region                string
	S3ForcePathStyle      bool
	AzureAccountURL       string
	AzureContainer        string
	AzureConnectionString string
}

func FromEnv(ctx context.Context) (dms.BlobStore, error) {
	cfg, err := configFromEnv()
	if err != nil {
		return nil, err
	}
	return New(ctx, cfg)
}

func configFromEnv() (Config, error) {
	forcePathStyle, err := envBool("OBJECT_STORAGE_S3_FORCE_PATH_STYLE", true)
	if err != nil {
		return Config{}, err
	}
	bucket := firstEnv("OBJECT_STORAGE_BUCKET", "S3_BUCKET")
	if bucket == "" {
		bucket = "dms"
	}
	region := firstEnv("OBJECT_STORAGE_REGION", "AWS_REGION", "AWS_DEFAULT_REGION")
	if region == "" {
		region = "us-east-1"
	}
	azureContainer := firstEnv("AZURE_STORAGE_CONTAINER", "OBJECT_STORAGE_CONTAINER", "OBJECT_STORAGE_BUCKET")
	return Config{
		Provider:              env("OBJECT_STORAGE_PROVIDER", "s3"),
		Bucket:                bucket,
		Endpoint:              firstEnv("OBJECT_STORAGE_ENDPOINT", "S3_ENDPOINT"),
		Region:                region,
		S3ForcePathStyle:      forcePathStyle,
		AzureAccountURL:       os.Getenv("AZURE_STORAGE_ACCOUNT_URL"),
		AzureContainer:        azureContainer,
		AzureConnectionString: os.Getenv("AZURE_STORAGE_CONNECTION_STRING"),
	}, nil
}

func New(ctx context.Context, cfg Config) (dms.BlobStore, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" {
		provider = "s3"
	}
	switch provider {
	case "s3":
		return newS3BlobStore(ctx, cfg)
	case "azure":
		return newAzureBlobStore(cfg)
	default:
		return nil, fmt.Errorf("unsupported OBJECT_STORAGE_PROVIDER %q (supported: s3, azure)", cfg.Provider)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}

func envBool(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}
