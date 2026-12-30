package s3

import (
	"context"
	stdErrors "errors"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/scalent.io/qms-backend/pkg/errors"
)

// mapAWSError converts a storage error into a safe errors.Response.
// The response message is a fixed constant and never contains AWS text,
// the bucket or the object key.
func mapAWSError(err error) errors.Response {
	if err == nil {
		return nil
	}

	var noSuchKey *types.NoSuchKey
	var notFound *types.NotFound
	if stdErrors.As(err, &noSuchKey) || stdErrors.As(err, &notFound) {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	var apiErr smithy.APIError
	if stdErrors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
	}

	if stdErrors.Is(err, context.DeadlineExceeded) {
		return errors.NewResponseError(http.StatusGatewayTimeout, errors.GATEWAY_TIMEOUT_ERROR)
	}

	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
