package service

import (
	"fmt"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

// Attachment type values (deviation_attachments.attachment_type enum).
const (
	ATTACHMENT_TYPE_DRAWING          = "DRAWING"
	ATTACHMENT_TYPE_REF_DOCUMENT     = "REF_DOCUMENT"
	ATTACHMENT_TYPE_IMMEDIATE_ACTION = "IMMEDIATE_ACTION"
	ATTACHMENT_TYPE_FEASIBILITY      = "FEASIBILITY"
	ATTACHMENT_TYPE_RISK             = "RISK"
	ATTACHMENT_TYPE_APPROVAL         = "APPROVAL"
	ATTACHMENT_TYPE_CAPA             = "CAPA"
	ATTACHMENT_TYPE_EFFECTIVENESS    = "EFFECTIVENESS"
)

// Per-route attachment-type allow-lists [ASSUMED, Open Question 7, except
// approval, CAPA and effectiveness which follow requirements 11.5, 12.8, 13.2].
var (
	// CreatePatchAttachmentTypes applies to the create and patch routes.
	CreatePatchAttachmentTypes = []string{ATTACHMENT_TYPE_DRAWING, ATTACHMENT_TYPE_REF_DOCUMENT, ATTACHMENT_TYPE_IMMEDIATE_ACTION}
	// AssessmentAttachmentTypes applies to the CFT assessment route.
	AssessmentAttachmentTypes = []string{ATTACHMENT_TYPE_FEASIBILITY, ATTACHMENT_TYPE_RISK}
	// ApprovalAttachmentTypes applies to the approval route.
	ApprovalAttachmentTypes = []string{ATTACHMENT_TYPE_APPROVAL}
	// CapaAttachmentTypes applies to the CAPA implementation route.
	CapaAttachmentTypes = []string{ATTACHMENT_TYPE_CAPA}
	// EffectivenessAttachmentTypes applies to the effectiveness route.
	EffectivenessAttachmentTypes = []string{ATTACHMENT_TYPE_EFFECTIVENESS}
)

// ValidateAttachmentTypes returns a 400 naming the category of the first file
// whose attachment type is not in allowed. It has no side effects.
func ValidateAttachmentTypes(files []entity.AttachmentInput, allowed []string) errors.Response {
	for _, f := range files {
		ok := false
		for _, a := range allowed {
			if f.AttachmentType == a {
				ok = true
				break
			}
		}
		if !ok {
			return errors.ResponseBadRequestError(fmt.Sprintf("%s: attachment category is not allowed for this request", attachmentCategoryLabel(f.AttachmentType)))
		}
	}
	return nil
}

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
	// MaxPerCategory is the maximum number of active files per attachment
	// category (existing plus new). Zero disables the per-category check.
	MaxPerCategory int
	// AllowedExtensions is the allow-list of lower-case file extensions with
	// the leading dot. Empty disables the extension check.
	AllowedExtensions map[string]struct{}
	// AllowedContentTypes is the allow-list of detected content types.
	AllowedContentTypes map[string]struct{}
}

// Limit values for deviation attachments (requirements 3.3 to 3.5).
// The detected content types are ASSUMED (requirements Open Question 23).
const (
	// DEFAULT_DEVIATION_MAX_ATTACHMENTS is 3 categories x 5 files per request.
	DEFAULT_DEVIATION_MAX_ATTACHMENTS  = 15
	DEFAULT_DEVIATION_MAX_PER_CATEGORY = 5
)

// DefaultDeviationAllowedExtensions returns the extensions accepted for deviation attachments.
func DefaultDeviationAllowedExtensions() map[string]struct{} {
	return map[string]struct{}{
		".pdf":  {},
		".png":  {},
		".jpg":  {},
		".jpeg": {},
	}
}

// DefaultDeviationAllowedContentTypes returns the allow-list of detected
// content types for deviation attachments [ASSUMED, Open Question 23].
func DefaultDeviationAllowedContentTypes() map[string]struct{} {
	return map[string]struct{}{
		"application/pdf": {},
		"image/png":       {},
		"image/jpeg":      {},
	}
}
