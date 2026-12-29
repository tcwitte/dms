package blobstore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type s3ClientStub struct {
	putInput    *s3.PutObjectInput
	getInput    *s3.GetObjectInput
	deleteInput *s3.DeleteObjectInput
	getOutput   *s3.GetObjectOutput
	deleteError error
}

func (s *s3ClientStub) PutObject(_ context.Context, input *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	s.putInput = input
	return &s3.PutObjectOutput{}, nil
}

func (s *s3ClientStub) GetObject(_ context.Context, input *s3.GetObjectInput, _ ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	s.getInput = input
	return s.getOutput, nil
}

func (s *s3ClientStub) DeleteObject(_ context.Context, input *s3.DeleteObjectInput, _ ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	s.deleteInput = input
	return &s3.DeleteObjectOutput{}, s.deleteError
}

func TestS3BlobStorePreservesObjectKeyBytesAndContentType(t *testing.T) {
	const bucket, key, mediaType = "documents", "doc/1/rev", "application/pdf"
	data := []byte("binary contents")
	client := &s3ClientStub{
		getOutput: &s3.GetObjectOutput{
			Body:        io.NopCloser(bytes.NewReader(data)),
			ContentType: aws.String(mediaType),
		},
	}
	store := &s3BlobStore{client: client, bucket: bucket}

	if err := store.Put(key, data, mediaType); err != nil {
		t.Fatal(err)
	}
	if aws.ToString(client.putInput.Bucket) != bucket || aws.ToString(client.putInput.Key) != key {
		t.Fatalf("put target = %q/%q", aws.ToString(client.putInput.Bucket), aws.ToString(client.putInput.Key))
	}
	if aws.ToString(client.putInput.ContentType) != mediaType {
		t.Fatalf("put content type = %q", aws.ToString(client.putInput.ContentType))
	}
	putData, err := io.ReadAll(client.putInput.Body)
	if err != nil || !bytes.Equal(putData, data) {
		t.Fatalf("put body = %q, err=%v", putData, err)
	}

	got, gotMediaType, err := store.Get(key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) || gotMediaType != mediaType {
		t.Fatalf("get result = %q, %q", got, gotMediaType)
	}
	if aws.ToString(client.getInput.Bucket) != bucket || aws.ToString(client.getInput.Key) != key {
		t.Fatalf("get target = %q/%q", aws.ToString(client.getInput.Bucket), aws.ToString(client.getInput.Key))
	}
}

func TestS3BlobStoreUsesS3DeleteOperationAndReturnsErrors(t *testing.T) {
	const bucket, key = "documents", "doc/1/rev"
	client := &s3ClientStub{}
	store := &s3BlobStore{client: client, bucket: bucket}

	if err := store.Delete(key); err != nil {
		t.Fatal(err)
	}
	if aws.ToString(client.deleteInput.Bucket) != bucket || aws.ToString(client.deleteInput.Key) != key {
		t.Fatalf("delete target = %q/%q", aws.ToString(client.deleteInput.Bucket), aws.ToString(client.deleteInput.Key))
	}

	client.deleteError = errors.New("storage unavailable")
	if err := store.Delete(key); !errors.Is(err, client.deleteError) {
		t.Fatalf("delete error = %v, want underlying failure", err)
	}
}
