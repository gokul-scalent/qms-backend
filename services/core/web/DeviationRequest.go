package web

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// bodyOverheadBytes is the allowance for the JSON "data" part and multipart framing.
const bodyOverheadBytes = 1 << 20

// maxListPage and maxListFilters bound the list query parameters.
const (
	maxListPage    = 100000
	maxListFilters = 20
)

// maxDeleteAttachmentUUIDs bounds deleteAttachmentUuids on one PATCH.
const maxDeleteAttachmentUUIDs = 100

// maxDeviationRequestBodyBytes derives the multipart body limit from the configured
// attachment limits: MaxAttachments * MaxFileSizeBytes + 1 MiB.
func (h CoreHandlerRegistry) maxDeviationRequestBodyBytes() int64 {
	l := h.Options.DeviationAttachmentLimits
	return int64(l.MaxAttachments)*l.MaxFileSizeBytes + bodyOverheadBytes
}

// respondDeviationBodyError writes a body parsing error. A 400 goes through
// ValidationErrorResponse so JSON and multipart share one error shape; any other
// status (for example 413) goes through ErrorResponse.
func respondDeviationBodyError(c *gin.Context, errResp errors.Response) {
	if errResp.StatusCode() == http.StatusBadRequest {
		httpUtils.ValidationErrorResponse(c, []apimodel.InvalidValidationError{{Field: formFieldData, Msg: errResp.Error()}}, nil)
		return
	}
	httpUtils.ErrorResponse(c, errResp, nil)
}

// CreateDeviationRequestHandler creates a DRAFT or SUBMITTED deviation request from a JSON
// or multipart body. The response data holds the public uuid and the request number
// (empty for drafts); no numeric ID is returned and the creator comes from the session.
func (h CoreHandlerRegistry) CreateDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: create deviation request started", reqID)

	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))

	var result entity.DeviationSubmission
	var errResp errors.Response
	switch mediaType {
	case "multipart/form-data":
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxDeviationRequestBodyBytes())
		req, files, parseErr := parseDeviationMultipart(c)
		if parseErr != nil {
			log.Error(parseErr.Error(), reqID)
			respondDeviationBodyError(c, parseErr)
			return
		}
		deviationRequestEntity := converter.DeviationRequestAPIToDeviationRequestEntity(req)
		result, errResp = h.Options.DeviationRequestService.CreateDeviationRequest(c.Request.Context(), deviationRequestEntity, files)
	case "application/json", "": // empty keeps clients that never sent a Content-Type working
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bodyOverheadBytes)
		deviationRequestRequest := &coreAPIModel.DeviationRequest{}
		validationErrors, err := validation.DecodeAndValidate(c.Request.Body, deviationRequestRequest, c)
		if err != nil {
			log.Error(err.Error(), reqID)
			httpUtils.ValidationErrorResponse(c, validationErrors, nil)
			return
		}
		deviationRequestEntity := converter.DeviationRequestAPIToDeviationRequestEntity(deviationRequestRequest)
		result, errResp = h.Options.DeviationRequestService.CreateDeviationRequest(c.Request.Context(), deviationRequestEntity, nil)
	default:
		log.Error("unsupported content type for create deviation request", reqID)
		httpUtils.ErrorResponse(c, errors.NewResponseError(http.StatusUnsupportedMediaType, "content type must be application/json or multipart/form-data"), nil)
		return
	}
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationRequest: create deviation request completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "DeviationRequest created successfully", gin.H{"uuid": result.UUID, "deviationRequestNo": result.DeviationRequestNo})
}

func (h CoreHandlerRegistry) PartialUpdateDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: partial update deviation request started", reqID)

	deviationRequestIDStr := c.Param("id")
	deviationRequestIDStr = strings.TrimSpace(deviationRequestIDStr)

	if _, err := uuid.Parse(deviationRequestIDStr); err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	log.Info("core>web>deviationRequest: partial deviation request update started for deviation request id "+deviationRequestIDStr, reqID)

	var (
		deviationRequestRequest *coreAPIModel.UpdateDeviationRequestRequest
		files                   []entity.AttachmentInput
		deleteUUIDs             []string
	)
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	switch mediaType {
	case "multipart/form-data":
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxDeviationRequestBodyBytes())
		var parseErr errors.Response
		deviationRequestRequest, files, deleteUUIDs, parseErr = parseDeviationPatchMultipart(c, maxDeleteAttachmentUUIDs)
		if parseErr != nil {
			log.Error(parseErr.Error(), reqID)
			httpUtils.ErrorResponse(c, parseErr, nil)
			return
		}
	case "application/json", "": // empty keeps clients that never sent a Content-Type working
		deviationRequestRequest = &coreAPIModel.UpdateDeviationRequestRequest{}
		validationErrors, err := validation.DecodeAndValidate(c.Request.Body, deviationRequestRequest, c)
		if err != nil {
			log.Error(err.Error(), reqID)
			httpUtils.ValidationErrorResponse(c, validationErrors, nil)
			return
		}
	default:
		log.Error("unsupported content type for partial update deviation request", reqID)
		httpUtils.ErrorResponse(c, errors.NewResponseError(http.StatusUnsupportedMediaType, "content type must be application/json or multipart/form-data"), nil)
		return
	}

	// Status DRAFT keeps the request a draft; SUBMITTED asks the service to submit it after the patch.
	submit := deviationRequestRequest.Status != nil && *deviationRequestRequest.Status == commonConstants.DEVIATION_REQUEST_STATUS_SUBMITTED
	if deviationRequestRequest.Status != nil && !submit && *deviationRequestRequest.Status != commonConstants.DEVIATION_REQUEST_STATUS_DRAFT {
		log.Error("invalid status in partial update", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("status must be DRAFT or SUBMITTED"), nil)
		return
	}

	patch := converter.UpdateDeviationRequestAPIRequestToDeviationRequestPatch(deviationRequestRequest)

	submission, errResp := h.Options.DeviationRequestService.PartialUpdateDeviationRequestWithAttachments(c.Request.Context(), deviationRequestIDStr, patch, files, deleteUUIDs, submit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}
	if submit {
		log.Info("core>web>deviationRequest: deviation request submitted for deviation request id "+deviationRequestIDStr, reqID)
		httpUtils.DataResponse(c, http.StatusOK, "deviation request submitted successfully", gin.H{"uuid": submission.UUID, "deviationRequestNo": submission.DeviationRequestNo})
		return
	}

	log.Info("core>web>deviationRequest: partial update deviation request completed successfully for deviation request id "+deviationRequestIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update deviation request completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: delete deviation request started", reqID)

	deviationRequestIDstr := c.Param("id")
	deviationRequestIDstr = strings.TrimSpace(deviationRequestIDstr)

	if _, err := uuid.Parse(deviationRequestIDstr); err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	errResp := h.Options.DeviationRequestService.DeleteDeviationRequest(c.Request.Context(), deviationRequestIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationRequest: delete deviation request completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation request deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetDeviationRequestbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: get deviation request started", reqID)

	deviationRequestIDstr := c.Param("id")
	deviationRequestIDstr = strings.TrimSpace(deviationRequestIDstr)

	if _, err := uuid.Parse(deviationRequestIDstr); err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	log.Info("core>web>deviationRequest: get deviation request started for deviation request id "+deviationRequestIDstr, reqID)

	detail, errResp := h.Options.DeviationRequestService.GetDeviationRequestbyUUID(c.Request.Context(), deviationRequestIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	deviationRequestResponse := converter.DeviationDetailEntityToDeviationDetailResponse(detail)

	log.Info("core>web>deviationRequest: deviation request fetched successfully for deviation request id "+deviationRequestIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation request fetched successfully", deviationRequestResponse)
}

// defaultDownloadFileName is used when the stored name is empty or sanitizes to nothing.
const defaultDownloadFileName = "attachment"

// sanitizeDownloadFileName removes path separators, quotes, control characters (CR, LF) and
// invalid UTF-8 so the name is safe in a Content-Disposition header.
func sanitizeDownloadFileName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToValidUTF8(name, "") {
		switch {
		case r < 0x20 || r == 0x7f || r == 0x85 || r == 0x2028 || r == 0x2029:
			continue
		case r == '"' || r == '\\' || r == '/' || r == ':':
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" || out == "." || out == ".." {
		return defaultDownloadFileName
	}
	if len(out) > 200 {
		out = strings.ToValidUTF8(out[:200], "")
	}
	return out
}

// DownloadDeviationAttachmentHandler streams one attachment of a deviation request. Both path ids
// must be UUIDs. The response is always an attachment download with nosniff; bucket and key are
// never exposed.
func (h CoreHandlerRegistry) DownloadDeviationAttachmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: download attachment started", reqID)

	requestUUID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(requestUUID); err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}
	attachmentUUID := strings.TrimSpace(c.Param("attachmentId"))
	if _, err := uuid.Parse(attachmentUUID); err != nil {
		log.Error("invalid attachment id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid attachment id"), nil)
		return
	}

	file, errResp := h.Options.DeviationRequestService.DownloadDeviationAttachment(c.Request.Context(), requestUUID, attachmentUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}
	if file.Body == nil {
		log.Error("download returned no body", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR), nil)
		return
	}
	defer file.Body.Close()

	contentType := "application/octet-stream"
	if mt, _, err := mime.ParseMediaType(file.ContentType); err == nil && mt != "" {
		contentType = mt
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": sanitizeDownloadFileName(file.FileName)})
	if disposition == "" {
		disposition = `attachment; filename="` + defaultDownloadFileName + `"`
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	if file.ContentLength > 0 {
		c.Header("Content-Length", strconv.FormatInt(file.ContentLength, 10))
	}
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, file.Body); err != nil {
		// Headers are already sent; all that is left is to log it.
		log.Error("download stream interrupted: "+err.Error(), reqID)
		return
	}
	log.Info("core>web>deviationRequest: download attachment completed", reqID)
}

func (h CoreHandlerRegistry) ListDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: deviation request list started", reqID)

	listFiltersRequest := apimodel.ListFiltersRequest{}

	queryParams := c.Request.URL.Query()

	// Always paginated: a missing page is page 1; a bad or out-of-range page is a 400.
	pageNo := 1
	if paramPageValue := strings.TrimSpace(queryParams.Get("page")); paramPageValue != "" {
		p, err := strconv.Atoi(paramPageValue)
		if err != nil || p < 1 || p > maxListPage {
			log.Error("invalid page", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("page must be a number between 1 and "+strconv.Itoa(maxListPage)), nil)
			return
		}
		pageNo = p
	}

	var filtersArray []apimodel.Filter
	if v := queryParams.Get("filtersJSON"); strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &filtersArray); err != nil || len(filtersArray) > maxListFilters {
			log.Error("invalid filtersJSON", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("filtersJSON is invalid"), nil)
			return
		}
	}

	var sortOption apimodel.SortOption
	if v := queryParams.Get("sortOptionJSON"); strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &sortOption); err != nil {
			log.Error("invalid sortOptionJSON", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("sortOptionJSON is invalid"), nil)
			return
		}
	}

	listFiltersRequest.Page = pageNo
	listFiltersRequest.Filters = filtersArray
	listFiltersRequest.SortOption = sortOption

	filterEntity := converter.FilterAPIRequestToFilterEntity(listFiltersRequest)

	totalRecords, items, errResp := h.Options.DeviationRequestService.ListDeviationRequest(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	deviationRequestResponse := converter.DeviationListEntityToDeviationListResponse(totalRecords, commonConstants.NO_OF_RECORDS_PER_PAGE, items)

	log.Info("core>web>deviationRequest: deviation request list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation requests fetched successfully", deviationRequestResponse)
}
