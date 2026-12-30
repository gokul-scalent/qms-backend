package s3

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/scalent.io/qms-backend/entity"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	pkgErrors "github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

const (
	defaultContentType  = "application/octet-stream"
	missingBodyMessage  = "file is required"
	invalidSizeMessage  = "file size is not allowed"
	unknownContentLenth = -1
)

// api is the subset of the SDK client used here. It lets tests run without AWS.
type api interface {
	PutObject(ctx context.Context, in *awss3.PutObjectInput, opts ...func(*awss3.Options)) (*awss3.PutObjectOutput, error)
	GetObject(ctx context.Context, in *awss3.GetObjectInput, opts ...func(*awss3.Options)) (*awss3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, in *awss3.DeleteObjectInput, opts ...func(*awss3.Options)) (*awss3.DeleteObjectOutput, error)
}

// Client uploads, downloads and deletes objects in private buckets. The bucket
// is passed per call. It never creates public or presigned URLs.
type Client struct {
	api           api
	maxUploadSize int64
}

// NewClient validates cfg and builds the SDK client with the default
// credential chain. It makes no network call.
func NewClient(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("s3 config: config is required")
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(cfg.Region))
	if err != nil {
		return nil, errors.New("s3 config: failed to load AWS configuration")
	}

	sdk := awss3.NewFromConfig(awsCfg, func(o *awss3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		}
		if cfg.UsePathStyle {
			o.UsePathStyle = true
		}
	})

	return &Client{api: sdk, maxUploadSize: cfg.MaxUploadSizeBytes}, nil
}

// UploadFile stores file.Body under key in bucket. It does not close file.Body.
func (c *Client) UploadFile(ctx context.Context, bucket, key string, file entity.FileUpload) pkgErrors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>aws>s3: UploadFile started", reqID)

	if !validateBucketName(bucket) {
		log.Error("core>internal>aws>s3: UploadFile failed: invalid bucket", reqID)
		return pkgErrors.ResponseBadRequestError(invalidBucketMessage)
	}
	if !validateObjectKey(key) {
		log.Error("core>internal>aws>s3: UploadFile failed: invalid file key", reqID)
		return pkgErrors.ResponseBadRequestError(invalidKeyMessage)
	}
	if file.Body == nil {
		log.Error("core>internal>aws>s3: UploadFile failed: missing body, key: "+key, reqID)
		return pkgErrors.ResponseBadRequestError(missingBodyMessage)
	}
	if file.Size <= 0 || file.Size > c.maxUploadSize {
		log.Error("core>internal>aws>s3: UploadFile failed: size not allowed, key: "+key, reqID)
		return pkgErrors.ResponseBadRequestError(invalidSizeMessage)
	}

	contentType := file.ContentType
	if contentType == "" {
		contentType = defaultContentType
	}

	in := &awss3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		Body:          file.Body,
		ContentLength: aws.Int64(file.Size),
		ContentType:   aws.String(contentType),
	}
	if file.FileName != "" {
		in.Metadata = map[string]string{originalFilenameMetadataKey: sanitizeFileNameForMetadata(file.FileName)}
	}
	_, err := c.api.PutObject(ctx, in)
	if err != nil {
		log.Error("core>internal>aws>s3: UploadFile failed: key: "+key+": "+err.Error(), reqID)
		return mapAWSError(err)
	}

	log.Info("core>internal>aws>s3: UploadFile completed", reqID)
	return nil
}

// DownloadFile returns a streaming body for key. The caller must close Body.
// On error the returned FileDownload is empty (nil Body).
func (c *Client) DownloadFile(ctx context.Context, bucket, key string) (entity.FileDownload, pkgErrors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>aws>s3: DownloadFile started", reqID)

	if !validateBucketName(bucket) {
		log.Error("core>internal>aws>s3: DownloadFile failed: invalid bucket", reqID)
		return entity.FileDownload{}, pkgErrors.ResponseBadRequestError(invalidBucketMessage)
	}
	if !validateObjectKey(key) {
		log.Error("core>internal>aws>s3: DownloadFile failed: invalid file key", reqID)
		return entity.FileDownload{}, pkgErrors.ResponseBadRequestError(invalidKeyMessage)
	}

	out, err := c.api.GetObject(ctx, &awss3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Error("core>internal>aws>s3: DownloadFile failed: key: "+key+": "+err.Error(), reqID)
		return entity.FileDownload{}, mapAWSError(err)
	}

	length := int64(unknownContentLenth)
	if out.ContentLength != nil {
		length = *out.ContentLength
	}
	contentType := defaultContentType
	if out.ContentType != nil && *out.ContentType != "" {
		contentType = *out.ContentType
	}
	download := entity.FileDownload{
		Body:          out.Body,
		ContentType:   contentType,
		ContentLength: length,
		FileName:      decodeFileNameFromMetadata(out.Metadata[originalFilenameMetadataKey]),
	}
	if out.LastModified != nil {
		download.LastModified = *out.LastModified
	}

	log.Info("core>internal>aws>s3: DownloadFile completed", reqID)
	return download, nil
}

// DeleteFile removes key from bucket. A missing key is not an error, because
// S3 DeleteObject succeeds for objects that do not exist.
func (c *Client) DeleteFile(ctx context.Context, bucket, key string) pkgErrors.Response {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>internal>aws>s3: DeleteFile started", reqID)

	if !validateBucketName(bucket) {
		log.Error("core>internal>aws>s3: DeleteFile failed: invalid bucket", reqID)
		return pkgErrors.ResponseBadRequestError(invalidBucketMessage)
	}
	if !validateObjectKey(key) {
		log.Error("core>internal>aws>s3: DeleteFile failed: invalid file key", reqID)
		return pkgErrors.ResponseBadRequestError(invalidKeyMessage)
	}

	_, err := c.api.DeleteObject(ctx, &awss3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Error("core>internal>aws>s3: DeleteFile failed: key: "+key+": "+err.Error(), reqID)
		return mapAWSError(err)
	}

	log.Info("core>internal>aws>s3: DeleteFile completed", reqID)
	return nil
}
