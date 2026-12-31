package service

import (
	"bytes"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const (
	// attachmentSniffBytes is the number of leading bytes http.DetectContentType inspects.
	attachmentSniffBytes = 512
	// zipContentType is what http.DetectContentType reports for OOXML (.docx, .xlsx) files.
	zipContentType = "application/zip"
)

// Messages returned to clients. They never include bucket, key or driver text.
const (
	deviationAttachmentTooManyMsg  = "too many attachments"
	deviationAttachmentEmptyMsg    = "attachment is empty"
	deviationAttachmentTooLargeMsg = "attachment exceeds the maximum allowed size"
	deviationAttachmentTypeMsg     = "attachment file type is not allowed"
	deviationAttachmentReadMsg     = "attachment could not be read"
	deviationAttachmentPlanIDMsg   = "action plan cannot be linked while creating a deviation request"
	deviationAttachmentMissingBody = "attachment content is missing"
)

// ValidatedAttachment is an attachment that passed validation. Body replays the
// bytes consumed while sniffing the content type, so it can be uploaded as is.
type ValidatedAttachment struct {
	Input               entity.AttachmentInput
	Body                io.Reader
	DetectedContentType string
}

// ValidateDeviationAttachments checks count, emptiness, size, detected content
// type and the OOXML extension rule for every file. It has no side effects
// beyond reading the first bytes of each file. A non-empty action plan ID is
// rejected on create because the deviation request does not exist yet.
func ValidateDeviationAttachments(files []entity.AttachmentInput, limits DeviationAttachmentLimits) ([]ValidatedAttachment, errors.Response) {
	if len(files) > limits.MaxAttachments {
		return nil, errors.ResponseBadRequestError(deviationAttachmentTooManyMsg)
	}
	validated := make([]ValidatedAttachment, 0, len(files))
	for _, f := range files {
		if f.ActionPlanID != 0 {
			return nil, errors.ResponseBadRequestError(deviationAttachmentPlanIDMsg)
		}
		if f.Body == nil {
			return nil, errors.ResponseBadRequestError(deviationAttachmentMissingBody)
		}
		if f.Size <= 0 {
			return nil, errors.ResponseBadRequestError(deviationAttachmentEmptyMsg)
		}
		if f.Size > limits.MaxFileSizeBytes {
			return nil, errors.ResponseBadRequestError(deviationAttachmentTooLargeMsg)
		}
		head := make([]byte, attachmentSniffBytes)
		n, err := io.ReadFull(f.Body, head)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return nil, errors.ResponseBadRequestError(deviationAttachmentReadMsg)
		}
		if n == 0 {
			return nil, errors.ResponseBadRequestError(deviationAttachmentEmptyMsg)
		}
		head = head[:n]
		detected := http.DetectContentType(head)
		if _, ok := limits.AllowedContentTypes[detected]; !ok {
			return nil, errors.ResponseBadRequestError(deviationAttachmentTypeMsg)
		}
		if detected == zipContentType && !isOOXMLExtension(f.FileName) {
			return nil, errors.ResponseBadRequestError(deviationAttachmentTypeMsg)
		}
		validated = append(validated, ValidatedAttachment{
			Input:               f,
			Body:                io.MultiReader(bytes.NewReader(head), f.Body),
			DetectedContentType: detected,
		})
	}
	return validated, nil
}

// isOOXMLExtension reports whether the file name ends in .docx or .xlsx.
func isOOXMLExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".docx" || ext == ".xlsx"
}
