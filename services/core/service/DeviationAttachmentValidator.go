package service

import (
	"bytes"
	"fmt"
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
	// attachmentDefaultCategory names the category in messages when none was sent.
	attachmentDefaultCategory = "attachment"
	bytesPerMB                = 1 << 20
)

// Messages returned to clients. They never include bucket, key or driver text.
// Messages that depend on a file or category are built by the helpers below.
const (
	deviationAttachmentTooManyMsg  = "too many attachments"
	deviationAttachmentReadMsg     = "attachment could not be read"
	deviationAttachmentPlanIDMsg   = "action plan cannot be linked while creating a deviation request"
	deviationAttachmentMissingBody = "attachment content is missing"
)

func attachmentCategoryLabel(category string) string {
	if category == "" {
		return attachmentDefaultCategory
	}
	return category
}

func attachmentCountMsg(category string, max int) string {
	return fmt.Sprintf("%s: at most %d files are allowed per category", attachmentCategoryLabel(category), max)
}

func attachmentEmptyMsg(category string) string {
	return fmt.Sprintf("%s: empty files are not allowed", attachmentCategoryLabel(category))
}

func attachmentSizeMsg(category string, maxBytes int64) string {
	return fmt.Sprintf("%s: each file must be at most %d MB", attachmentCategoryLabel(category), maxBytes/bytesPerMB)
}

func attachmentTypeMsg(category string) string {
	return fmt.Sprintf("%s: only PDF, PNG, JPG and JPEG files are allowed", attachmentCategoryLabel(category))
}

// ValidatedAttachment is an attachment that passed validation. Body replays the
// bytes consumed while sniffing the content type, so it can be uploaded as is.
type ValidatedAttachment struct {
	Input               entity.AttachmentInput
	Body                io.Reader
	DetectedContentType string
}

// ValidateDeviationAttachments checks the total count, the per-category count
// (existing active files plus the new ones), emptiness, size, file extension and
// detected content type of every file. existing maps an attachment category to
// the number of active attachments already stored; nil means none. It has no side
// effects beyond reading the first bytes of each file. A non-empty action plan ID
// is rejected on create because the deviation request does not exist yet.
func ValidateDeviationAttachments(files []entity.AttachmentInput, limits DeviationAttachmentLimits, existing map[string]int) ([]ValidatedAttachment, errors.Response) {
	if len(files) > limits.MaxAttachments {
		return nil, errors.ResponseBadRequestError(deviationAttachmentTooManyMsg)
	}
	if limits.MaxPerCategory > 0 {
		counts := make(map[string]int, len(files))
		for _, f := range files {
			counts[f.AttachmentType]++
			if existing[f.AttachmentType]+counts[f.AttachmentType] > limits.MaxPerCategory {
				return nil, errors.ResponseBadRequestError(attachmentCountMsg(f.AttachmentType, limits.MaxPerCategory))
			}
		}
	}
	validated := make([]ValidatedAttachment, 0, len(files))
	for _, f := range files {
		if f.ActionPlanUUID != "" {
			return nil, errors.ResponseBadRequestError(deviationAttachmentPlanIDMsg)
		}
		if f.Body == nil {
			return nil, errors.ResponseBadRequestError(deviationAttachmentMissingBody)
		}
		if f.Size <= 0 {
			return nil, errors.ResponseBadRequestError(attachmentEmptyMsg(f.AttachmentType))
		}
		if f.Size > limits.MaxFileSizeBytes {
			return nil, errors.ResponseBadRequestError(attachmentSizeMsg(f.AttachmentType, limits.MaxFileSizeBytes))
		}
		if len(limits.AllowedExtensions) > 0 {
			ext := strings.ToLower(filepath.Ext(f.FileName))
			if _, ok := limits.AllowedExtensions[ext]; !ok {
				return nil, errors.ResponseBadRequestError(attachmentTypeMsg(f.AttachmentType))
			}
		}
		head := make([]byte, attachmentSniffBytes)
		n, err := io.ReadFull(f.Body, head)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return nil, errors.ResponseBadRequestError(deviationAttachmentReadMsg)
		}
		if n == 0 {
			return nil, errors.ResponseBadRequestError(attachmentEmptyMsg(f.AttachmentType))
		}
		head = head[:n]
		detected := http.DetectContentType(head)
		if _, ok := limits.AllowedContentTypes[detected]; !ok {
			return nil, errors.ResponseBadRequestError(attachmentTypeMsg(f.AttachmentType))
		}
		validated = append(validated, ValidatedAttachment{
			Input:               f,
			Body:                io.MultiReader(bytes.NewReader(head), f.Body),
			DetectedContentType: detected,
		})
	}
	return validated, nil
}
