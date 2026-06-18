// Copyright 2022 - offen.software <hioffen@posteo.de>
// SPDX-License-Identifier: MPL-2.0

package s3_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/minio/minio-go/v7"
	miniocreds "github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/offen/docker-volume-backup/internal/storage"
	"github.com/offen/docker-volume-backup/internal/storage/s3"
)

// TestGarageUpload is an integration test that uploads a file to a real S3/Garage
// bucket and verifies it lands there. It is skipped unless all required env vars
// are present.
//
// Required env vars (export from ~/.backup.env before running):
//
//	AWS_ACCESS_KEY_ID
//	AWS_SECRET_ACCESS_KEY
//	AWS_ENDPOINT
//	AWS_S3_BUCKET_NAME
//
// Optional:
//
//	AWS_S3_REGION   (e.g. "garage")
//	AWS_S3_PATH     subfolder inside the bucket (default: "")
func TestGarageUpload(t *testing.T) {
	accessKey := os.Getenv("AWS_ACCESS_KEY_ID")
	secretKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
	endpoint := os.Getenv("AWS_ENDPOINT")
	bucket := os.Getenv("AWS_S3_BUCKET_NAME")

	if accessKey == "" || secretKey == "" || endpoint == "" || bucket == "" {
		t.Skip("set AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_ENDPOINT, AWS_S3_BUCKET_NAME to run this test")
	}

	region := os.Getenv("AWS_S3_REGION")
	remotePath := os.Getenv("AWS_S3_PATH")

	cfg := s3.Config{
		Endpoint:      endpoint,
		AccessKeyID:   accessKey,
		SecretAccessKey: secretKey,
		EndpointProto: "https",
		Region:        region,
		BucketName:    bucket,
		RemotePath:    remotePath,
	}

	logFunc := func(level storage.LogLevel, context, msg string, params ...any) {
		t.Logf("[%s] %s", context, fmt.Sprintf(msg, params...))
	}

	backend, err := s3.NewStorageBackend(cfg, logFunc)
	if err != nil {
		t.Fatalf("NewStorageBackend: %v", err)
	}

	// Create a temp file to upload.
	f, err := os.CreateTemp("", "dvb-integration-*.tar.gz")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString("docker-volume-backup garage integration test\n"); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	f.Close()

	// Upload.
	if err := backend.Copy(f.Name()); err != nil {
		t.Fatalf("Copy: %v", err)
	}

	// Verify the object exists in the bucket via a direct minio client.
	mc, err := minio.New(endpoint, &minio.Options{
		Creds:  miniocreds.NewStaticV4(accessKey, secretKey, ""),
		Secure: true,
		Region: region,
	})
	if err != nil {
		t.Fatalf("minio.New for verification: %v", err)
	}

	objectKey := filepath.Join(remotePath, filepath.Base(f.Name()))
	info, err := mc.StatObject(context.Background(), bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		t.Fatalf("object %q not found in bucket %q: %v", objectKey, bucket, err)
	}
	t.Logf("Object verified: key=%s size=%d etag=%s", info.Key, info.Size, info.ETag)

	// Clean up the test object.
	if err := mc.RemoveObject(context.Background(), bucket, objectKey, minio.RemoveObjectOptions{}); err != nil {
		t.Logf("warning: failed to remove test object %q: %v", objectKey, err)
	} else {
		t.Logf("Test object removed from bucket.")
	}
}
