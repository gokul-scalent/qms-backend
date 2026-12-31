package service

// BucketResolver resolves storage bucket names for modules. The app layer
// provides the implementation so this package does not import internal/aws/s3.
type BucketResolver interface {
	// DeviationBucket returns the Deviation module bucket and true only when it is configured.
	DeviationBucket() (string, bool)
}

// DeviationAttachmentLimits holds the validation limits for deviation attachments.
type DeviationAttachmentLimits struct {
	// MaxAttachments is the maximum number of files per create request.
	MaxAttachments int
	// MaxFileSizeBytes is the maximum size of one file.
	MaxFileSizeBytes int64
	// AllowedContentTypes is the allow-list of detected content types.
	AllowedContentTypes map[string]struct{}
}

// Assumed defaults, not confirmed by the business (requirements Open Questions 1 and 2).
const (
	DEFAULT_DEVIATION_MAX_ATTACHMENTS = 10
)

// DefaultDeviationAllowedContentTypes returns the assumed allow-list of detected
// content types. OOXML files (.docx, .xlsx) are detected as application/zip.
func DefaultDeviationAllowedContentTypes() map[string]struct{} {
	return map[string]struct{}{
		"application/pdf":           {},
		"image/png":                 {},
		"image/jpeg":                {},
		"text/plain; charset=utf-8": {},
		"application/zip":           {},
	}
}
