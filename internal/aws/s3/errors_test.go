package s3

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

func randomText(r *rand.Rand, prefix string) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	n := 12 + r.Intn(20)
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[r.Intn(len(letters))]
	}
	return prefix + string(b)
}

// Feature: s3-common-file-utility, Property 8
// Validates: Requirements 5.1, 5.2, 5.3, 5.4
func TestMapAWSError_Property(t *testing.T) {
	r := rand.New(rand.NewSource(8))

	for i := 0; i < 200; i++ {
		text := randomText(r, "sdk-")
		bucket := randomText(r, "bucket-")
		key := randomText(r, "key-")
		full := fmt.Sprintf("%s bucket=%s key=%s", text, bucket, key)

		tests := []struct {
			name       string
			err        error
			wantStatus int
			wantMsg    string
		}{
			{"NoSuchKey", &types.NoSuchKey{Message: &full}, http.StatusNotFound, errors.NOT_FOUND_ERROR},
			{"NotFound", &types.NotFound{Message: &full}, http.StatusNotFound, errors.NOT_FOUND_ERROR},
			{"wrapped NoSuchKey", fmt.Errorf("op %s: %w", key, &types.NoSuchKey{Message: &full}), http.StatusNotFound, errors.NOT_FOUND_ERROR},
			{"generic NoSuchKey", &smithy.GenericAPIError{Code: "NoSuchKey", Message: full}, http.StatusNotFound, errors.NOT_FOUND_ERROR},
			{"generic NotFound", &smithy.GenericAPIError{Code: "NotFound", Message: full}, http.StatusNotFound, errors.NOT_FOUND_ERROR},
			{"deadline exceeded", context.DeadlineExceeded, http.StatusGatewayTimeout, errors.GATEWAY_TIMEOUT_ERROR},
			{"wrapped deadline exceeded", fmt.Errorf("%s: %w", full, context.DeadlineExceeded), http.StatusGatewayTimeout, errors.GATEWAY_TIMEOUT_ERROR},
			{"generic AccessDenied", &smithy.GenericAPIError{Code: "AccessDenied", Message: full}, http.StatusInternalServerError, errors.INTERNAL_SERVER_ERROR},
			{"plain error", fmt.Errorf("%s", full), http.StatusInternalServerError, errors.INTERNAL_SERVER_ERROR},
		}

		for _, tt := range tests {
			got := mapAWSError(tt.err)
			if got == nil {
				t.Fatalf("iter %d %s: got nil response", i, tt.name)
			}
			if got.StatusCode() != tt.wantStatus {
				t.Fatalf("iter %d %s: status = %d, want %d", i, tt.name, got.StatusCode(), tt.wantStatus)
			}
			msg := got.Error()
			if msg != tt.wantMsg {
				t.Fatalf("iter %d %s: message = %q, want %q", i, tt.name, msg, tt.wantMsg)
			}
			for _, leak := range []string{text, bucket, key, tt.err.Error()} {
				if strings.Contains(msg, leak) {
					t.Fatalf("iter %d %s: message %q leaks %q", i, tt.name, msg, leak)
				}
			}
		}
	}
}

func TestMapAWSError_Nil(t *testing.T) {
	if got := mapAWSError(nil); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}
