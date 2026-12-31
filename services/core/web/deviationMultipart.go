package web

import (
	"encoding/json"
	stdErrors "errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/validation"
)

const (
	// Form field names of the multipart create contract.
	formFieldData            = "data"
	formFieldAttachments     = "attachments"
	formFieldAttachmentTypes = "attachmentTypes"
	formFieldActionPlanIDs   = "actionPlanIds"

	// maxAttachmentTypeLength is the longest accepted attachmentTypes value.
	maxAttachmentTypeLength = 50
	// multipartMemoryBytes is how much of the form is kept in memory; the rest spills to temp files.
	multipartMemoryBytes = 8 << 20
)

var attachmentTypePattern = regexp.MustCompile(`^[A-Za-z0-9_ -]+$`)

// parseDeviationMultipart reads a multipart deviation create request: the JSON in
// "data" plus the paired "attachments", "attachmentTypes" and "actionPlanIds" fields.
// The returned AttachmentInput bodies are open and are closed when the form is
// removed, so callers must finish using them before the request ends.
// createdBy, file paths, buckets and keys are never read from the client.
// Violations return a 400, except a body over the MaxBytesReader limit (413).
func parseDeviationMultipart(c *gin.Context) (*coreAPIModel.DeviationRequest, []entity.AttachmentInput, errors.Response) {
	if err := c.Request.ParseMultipartForm(multipartMemoryBytes); err != nil {
		var maxErr *http.MaxBytesError
		if stdErrors.As(err, &maxErr) {
			return nil, nil, errors.NewResponseError(http.StatusRequestEntityTooLarge, "request body too large")
		}
		return nil, nil, errors.ResponseBadRequestError("invalid multipart form")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, nil, errors.ResponseBadRequestError("invalid multipart form")
	}

	req, errResp := decodeDeviationData(form.Value[formFieldData])
	if errResp != nil {
		return nil, nil, errResp
	}

	files := form.File[formFieldAttachments]
	if len(files) == 0 {
		return req, nil, nil
	}

	types := form.Value[formFieldAttachmentTypes]
	if len(types) != len(files) {
		return nil, nil, errors.ResponseBadRequestError("attachmentTypes must have one value per attachment")
	}
	planIDs := form.Value[formFieldActionPlanIDs]
	if len(planIDs) != 0 && len(planIDs) != len(files) {
		return nil, nil, errors.ResponseBadRequestError("actionPlanIds must have one value per attachment")
	}

	inputs := make([]entity.AttachmentInput, 0, len(files))
	for i, fh := range files {
		attachmentType := strings.TrimSpace(types[i])
		if len(attachmentType) == 0 || len(attachmentType) > maxAttachmentTypeLength ||
			!attachmentTypePattern.MatchString(attachmentType) {
			return nil, nil, errors.ResponseBadRequestError("invalid attachment type")
		}
		planID := 0
		if len(planIDs) > 0 {
			raw := strings.TrimSpace(planIDs[i])
			if raw != "" {
				n, err := strconv.Atoi(raw)
				if err != nil || n <= 0 {
					return nil, nil, errors.ResponseBadRequestError("invalid action plan id")
				}
				planID = n
			}
		}
		f, err := fh.Open()
		if err != nil {
			return nil, nil, errors.ResponseBadRequestError("unable to read attachment")
		}
		// The multipart form owns the underlying data; RemoveAll (run by net/http
		// after the handler returns) releases it, so the reader is not closed here.
		inputs = append(inputs, entity.AttachmentInput{
			Body:           f,
			Size:           fh.Size,
			FileName:       fh.Filename,
			DeclaredType:   fh.Header.Get("Content-Type"),
			AttachmentType: attachmentType,
			ActionPlanID:   planID,
		})
	}
	return req, inputs, nil
}

// decodeDeviationData strictly decodes the single "data" JSON value and validates it
// with the same binding rules the JSON create endpoint uses.
func decodeDeviationData(values []string) (*coreAPIModel.DeviationRequest, errors.Response) {
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return nil, errors.ResponseBadRequestError("data is required")
	}
	dec := json.NewDecoder(strings.NewReader(values[0]))
	dec.DisallowUnknownFields()
	req := &coreAPIModel.DeviationRequest{}
	if err := dec.Decode(req); err != nil {
		return nil, errors.ResponseBadRequestError("data is not valid JSON for a deviation request")
	}
	// Reject trailing content after the JSON value.
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.ResponseBadRequestError("data is not valid JSON for a deviation request")
	}
	if err := binding.Validator.ValidateStruct(req); err != nil {
		_, msgs := validation.ValidationError(err)
		if len(msgs) == 0 {
			return nil, errors.ResponseBadRequestError("data failed validation")
		}
		return nil, errors.ResponseBadRequestError(strings.Join(msgs, "; "))
	}
	return req, nil
}
