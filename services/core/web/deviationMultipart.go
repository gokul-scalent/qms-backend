package web

import (
	"encoding/json"
	stdErrors "errors"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/google/uuid"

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
	// formFieldDeleteAttachmentUUIDs lists attachments to soft-delete on PATCH.
	formFieldDeleteAttachmentUUIDs = "deleteAttachmentUuids"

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

	inputs, errResp := buildAttachmentInputs(form)
	if errResp != nil {
		return nil, nil, errResp
	}
	return req, inputs, nil
}

// buildAttachmentInputs pairs the "attachments" files with "attachmentTypes" and the
// optional "actionPlanIds". It returns nil when the form carries no files.
func buildAttachmentInputs(form *multipart.Form) ([]entity.AttachmentInput, errors.Response) {
	files := form.File[formFieldAttachments]
	if len(files) == 0 {
		return nil, nil
	}

	types := form.Value[formFieldAttachmentTypes]
	if len(types) != len(files) {
		return nil, errors.ResponseBadRequestError("attachmentTypes must have one value per attachment")
	}
	planIDs := form.Value[formFieldActionPlanIDs]
	if len(planIDs) != 0 && len(planIDs) != len(files) {
		return nil, errors.ResponseBadRequestError("actionPlanIds must have one value per attachment")
	}

	inputs := make([]entity.AttachmentInput, 0, len(files))
	for i, fh := range files {
		attachmentType := strings.TrimSpace(types[i])
		if len(attachmentType) == 0 || len(attachmentType) > maxAttachmentTypeLength ||
			!attachmentTypePattern.MatchString(attachmentType) {
			return nil, errors.ResponseBadRequestError("invalid attachment type")
		}
		planUUID := ""
		if len(planIDs) > 0 {
			planUUID = strings.TrimSpace(planIDs[i])
			if planUUID != "" {
				if _, err := uuid.Parse(planUUID); err != nil {
					return nil, errors.ResponseBadRequestError("invalid action plan id")
				}
			}
		}
		f, err := fh.Open()
		if err != nil {
			return nil, errors.ResponseBadRequestError("unable to read attachment")
		}
		// The multipart form owns the underlying data; RemoveAll (run by net/http
		// after the handler returns) releases it, so the reader is not closed here.
		inputs = append(inputs, entity.AttachmentInput{
			Body:           f,
			Size:           fh.Size,
			FileName:       fh.Filename,
			DeclaredType:   fh.Header.Get("Content-Type"),
			AttachmentType: attachmentType,
			ActionPlanUUID: planUUID,
		})
	}
	return inputs, nil
}

// decodeDeviationData strictly decodes the single "data" JSON value and validates it
// with the same binding rules the JSON create endpoint uses.
func decodeDeviationData(values []string) (*coreAPIModel.DeviationRequest, errors.Response) {
	req := &coreAPIModel.DeviationRequest{}
	if errResp := decodeStrictData(values, req); errResp != nil {
		return nil, errResp
	}
	return req, nil
}

// decodeStrictData decodes the single "data" form value into dst, rejecting unknown
// fields and trailing content, then applies dst's binding tags.
func decodeStrictData(values []string, dst interface{}) errors.Response {
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return errors.ResponseBadRequestError("data is required")
	}
	dec := json.NewDecoder(strings.NewReader(values[0]))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.ResponseBadRequestError("data is not valid JSON for a deviation request")
	}
	// Reject trailing content after the JSON value.
	if _, err := dec.Token(); err != io.EOF {
		return errors.ResponseBadRequestError("data is not valid JSON for a deviation request")
	}
	if err := binding.Validator.ValidateStruct(dst); err != nil {
		_, msgs := validation.ValidationError(err)
		if len(msgs) == 0 {
			return errors.ResponseBadRequestError("data failed validation")
		}
		return errors.ResponseBadRequestError(strings.Join(msgs, "; "))
	}
	return nil
}

// parseDeviationPatchMultipart reads a multipart PATCH: the optional JSON "data"
// (UpdateDeviationRequestRequest fields), the paired attachment fields and the
// repeated "deleteAttachmentUuids" values. Every part is optional. Violations
// return a 400, except a body over the MaxBytesReader limit (413).
func parseDeviationPatchMultipart(c *gin.Context, maxDeletes int) (*coreAPIModel.UpdateDeviationRequestRequest, []entity.AttachmentInput, []string, errors.Response) {
	if err := c.Request.ParseMultipartForm(multipartMemoryBytes); err != nil {
		var maxErr *http.MaxBytesError
		if stdErrors.As(err, &maxErr) {
			return nil, nil, nil, errors.NewResponseError(http.StatusRequestEntityTooLarge, "request body too large")
		}
		return nil, nil, nil, errors.ResponseBadRequestError("invalid multipart form")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, nil, nil, errors.ResponseBadRequestError("invalid multipart form")
	}

	req := &coreAPIModel.UpdateDeviationRequestRequest{}
	if values := form.Value[formFieldData]; len(values) > 0 {
		if errResp := decodeStrictData(values, req); errResp != nil {
			return nil, nil, nil, errResp
		}
	}

	deletes, errResp := parseDeleteAttachmentUUIDs(form.Value[formFieldDeleteAttachmentUUIDs], maxDeletes)
	if errResp != nil {
		return nil, nil, nil, errResp
	}
	inputs, errResp := buildAttachmentInputs(form)
	if errResp != nil {
		return nil, nil, nil, errResp
	}
	return req, inputs, deletes, nil
}

// parseDeleteAttachmentUUIDs validates each value as a UUID and returns the values in
// canonical form without duplicates. More than limit values is a 400.
func parseDeleteAttachmentUUIDs(values []string, limit int) ([]string, errors.Response) {
	if len(values) > limit {
		return nil, errors.ResponseBadRequestError("too many attachments to delete")
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, errors.ResponseBadRequestError("invalid attachment uuid")
		}
		canonical := id.String()
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		out = append(out, canonical)
	}
	return out, nil
}

// parseDataMultipart reads a multipart body made of a required JSON "data" part,
// decoded strictly into dst (unknown fields rejected, binding tags applied), plus the
// paired "attachments" and "attachmentTypes" fields. The attachment type allow-list is
// checked by the service. Violations return a 400, except a body over the
// MaxBytesReader limit (413).
func parseDataMultipart(c *gin.Context, dst interface{}) ([]entity.AttachmentInput, errors.Response) {
	if err := c.Request.ParseMultipartForm(multipartMemoryBytes); err != nil {
		var maxErr *http.MaxBytesError
		if stdErrors.As(err, &maxErr) {
			return nil, errors.NewResponseError(http.StatusRequestEntityTooLarge, "request body too large")
		}
		return nil, errors.ResponseBadRequestError("invalid multipart form")
	}
	form := c.Request.MultipartForm
	if form == nil {
		return nil, errors.ResponseBadRequestError("invalid multipart form")
	}
	if errResp := decodeStrictData(form.Value[formFieldData], dst); errResp != nil {
		return nil, errResp
	}
	return buildAttachmentInputs(form)
}
