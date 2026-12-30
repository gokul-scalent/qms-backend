//go:build integration

package s3

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"github.com/scalent.io/qms-backend/entity"
)

// Environment variables for the integration test. The bucket must be a
// dedicated test bucket (or a LocalStack/MinIO bucket); it is never read from
// config.yaml so a shared or production bucket cannot be used by accident.
const (
	envEndpoint     = "S3_TEST_ENDPOINT"
	envBucket       = "S3_TEST_BUCKET"
	envRegion       = "S3_TEST_REGION"
	envUsePathStyle = "S3_TEST_USE_PATH_STYLE"
)

func TestIntegration_UploadDownloadRoundTrip(t *testing.T) {
	bucket := os.Getenv(envBucket)
	region := os.Getenv(envRegion)
	if bucket == "" || region == "" {
		t.Skipf("NOT RUN: set %s and %s (and optionally %s, %s) to run the S3 round trip against a dedicated test bucket",
			envBucket, envRegion, envEndpoint, envUsePathStyle)
	}
	endpoint := os.Getenv(envEndpoint)
	usePathStyle := strings.EqualFold(os.Getenv(envUsePathStyle), "true")

	cfg := &Config{
		Region:             region,
		Modules:            ModuleBuckets{Deviation: bucket},
		Endpoint:           endpoint,
		UsePathStyle:       usePathStyle,
		MaxUploadSizeBytes: 1 << 20,
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Separate SDK client, used only for cleanup.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		t.Fatalf("load AWS config: %v", err)
	}
	sdk := awss3.NewFromConfig(awsCfg, func(o *awss3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
		o.UsePathStyle = usePathStyle
	})

	key, errResp := BuildObjectKey("integration-test/"+uuid.NewString(), "round-trip.bin")
	if errResp != nil {
		t.Fatalf("BuildObjectKey: %v", errResp.Error())
	}
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer ccancel()
		if _, derr := sdk.DeleteObject(cctx, &awss3.DeleteObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		}); derr != nil {
			t.Logf("cleanup: failed to delete test object %q: %v", key, derr)
		}
	})

	payload := make([]byte, 4096)
	if _, err := rand.Read(payload); err != nil {
		t.Fatalf("random bytes: %v", err)
	}

	if errResp := client.UploadFile(ctx, bucket, key, entity.FileUpload{
		Body:        bytes.NewReader(payload),
		Size:        int64(len(payload)),
		ContentType: "application/octet-stream",
		FileName:    "round-trip.bin",
	}); errResp != nil {
		t.Fatalf("UploadFile: %v", errResp.Error())
	}

	got, errResp := client.DownloadFile(ctx, bucket, key)
	if errResp != nil {
		t.Fatalf("DownloadFile: %v", errResp.Error())
	}
	defer got.Body.Close()

	data, err := io.ReadAll(got.Body)
	if err != nil {
		t.Fatalf("read download body: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("downloaded bytes differ from uploaded bytes (got %d bytes, want %d)", len(data), len(payload))
	}
	if got.ContentLength != int64(len(payload)) {
		t.Fatalf("content length = %d, want %d", got.ContentLength, len(payload))
	}
}
