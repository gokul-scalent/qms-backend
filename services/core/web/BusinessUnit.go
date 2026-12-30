package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
)

const (
	buMaxBodyBytes    = 64 * 1024
	buMaxPage         = 100000
	buMaxSearchLength = 100
	buMaxFilters      = 10
	buMaxQueryJSON    = 4096
)

// buValidationFailed responds 400 with field-level errors.
func buValidationFailed(c *gin.Context, fieldErrors []apimodel.InvalidValidationError) {
	if fieldErrors == nil {
		fieldErrors = []apimodel.InvalidValidationError{}
	}
	httpUtils.ValidationErrorResponse(c, fieldErrors, nil)
}

func bindCreateBURequest(c *gin.Context, reqID string) (*coreAPIModel.CreateBURequest, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, buMaxBodyBytes)

	req := &coreAPIModel.CreateBURequest{}

	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error("core>web>bu: create request validation failed", reqID)
		buValidationFailed(c, validationErrors)
		return nil, false
	}

	var missing []apimodel.InvalidValidationError

	if strings.TrimSpace(req.PlantUUID) == "" {
		missing = append(missing, apimodel.InvalidValidationError{
			Field: "plantUuid",
			Msg:   "plantUuid is required",
		})
	}

	if strings.TrimSpace(req.Code) == "" {
		missing = append(missing, apimodel.InvalidValidationError{
			Field: "code",
			Msg:   "code is required",
		})
	}

	if strings.TrimSpace(req.Name) == "" {
		missing = append(missing, apimodel.InvalidValidationError{
			Field: "name",
			Msg:   "name is required",
		})
	}

	if len(missing) > 0 {
		log.Error("core>web>bu: create required fields empty after trim", reqID)
		buValidationFailed(c, missing)
		return nil, false
	}

	return req, true
}

func bindUpdateBURequest(c *gin.Context, reqID string) (*coreAPIModel.UpdateBURequest, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, buMaxBodyBytes)

	req := &coreAPIModel.UpdateBURequest{}

	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error("core>web>bu: update request validation failed", reqID)
		buValidationFailed(c, validationErrors)
		return nil, false
	}

	return req, true
}

// parseBUUUID reads and validates the :uuid path parameter.
func parseBUUUID(c *gin.Context, reqID string) (string, bool) {
	raw := strings.TrimSpace(c.Param("id"))

	parsedUUID, err := uuid.Parse(raw)
	if err != nil {
		log.Error("core>web>bu: invalid business unit uuid", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid business unit uuid"), nil)
		return "", false
	}

	return parsedUUID.String(), true
}

// parseBUPlantUUIDFilter validates the optional plantUuid list query parameter.
// An empty value means no plant filter is applied.
func parseBUPlantUUIDFilter(queryParams url.Values, reqID string) (string, bool) {
	raw := strings.TrimSpace(queryParams.Get("plantUuid"))
	if raw == "" {
		return "", true
	}
	if _, err := uuid.Parse(raw); err != nil {
		log.Error("core>web>bu: invalid plant uuid filter", reqID)
		return "", false
	}
	return raw, true
}

func (h CoreHandlerRegistry) CreateBUHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>bu: create business unit started", reqID)

	req, ok := bindCreateBURequest(c, reqID)
	if !ok {
		return
	}

	_, errResp := h.Options.BUService.CreateBU(c.Request.Context(), converter.BUAPIToBUEntity(req))
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>bu: create business unit completed", reqID)
	httpUtils.DataResponse(c, http.StatusCreated, "business unit created successfully", nil)
}

func (h CoreHandlerRegistry) GetBUByUUIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>bu: get business unit started", reqID)

	buUUID, ok := parseBUUUID(c, reqID)
	if !ok {
		return
	}

	bu, errResp := h.Options.BUService.GetBUByUUID(c.Request.Context(), buUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>bu: get business unit completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business unit fetched successfully", converter.BUEntityToBUResponse(bu))
}

func (h CoreHandlerRegistry) ListBUHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>bu: business unit list started", reqID)

	queryParams := c.Request.URL.Query()

	pageNo := 1
	if pageStr := strings.TrimSpace(queryParams.Get("page")); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 || p > buMaxPage {
			log.Error("core>web>bu: invalid page", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid page"), nil)
			return
		}
		pageNo = p
	}

	search := strings.TrimSpace(queryParams.Get("search"))
	if utf8.RuneCountInString(search) > buMaxSearchLength {
		log.Error("core>web>bu: search too long", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("search is too long"), nil)
		return
	}

	filtersArray := []apimodel.Filter{}
	if raw := strings.TrimSpace(queryParams.Get("filtersJSON")); raw != "" {
		if len(raw) > buMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}

		if err := json.Unmarshal([]byte(raw), &filtersArray); err != nil || len(filtersArray) > buMaxFilters {
			log.Error("core>web>bu: invalid filters", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}
	}

	var sortOption apimodel.SortOption
	if raw := strings.TrimSpace(queryParams.Get("sortOptionJSON")); raw != "" {
		if len(raw) > buMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sort option"), nil)
			return
		}

		if err := json.Unmarshal([]byte(raw), &sortOption); err != nil {
			log.Error("core>web>bu: invalid sort option", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sort option"), nil)
			return
		}
	}

	plantUUID, ok := parseBUPlantUUIDFilter(queryParams, reqID)
	if !ok {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid plant uuid"), nil)
		return
	}

	filterEntity := converter.FilterAPIRequestToFilterEntity(apimodel.ListFiltersRequest{
		Page:         pageNo,
		Filters:      filtersArray,
		SortOption:   sortOption,
		SearchString: search,
	})

	totalRecords, totalFilteredRecords, businessUnits, errResp := h.Options.BUService.ListBUs(c.Request.Context(), &filterEntity, plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	items := make([]coreAPIModel.BUResponse, 0, len(businessUnits))

	for _, bu := range businessUnits {
		items = append(items, converter.BUEntityToBUResponse(bu))
	}

	resp := coreAPIModel.BUListResponse{
		TotalRecords:         totalRecords,
		TotalFilteredRecords: totalFilteredRecords,
		NoOfRecordsPerPage:   commonConstants.NO_OF_RECORDS_PER_PAGE,
		BusinessUnits:        items,
	}

	log.Info("core>web>bu: business unit list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business units fetched successfully", resp)
}

func (h CoreHandlerRegistry) UpdateBUHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>bu: update business unit started", reqID)

	buUUID, ok := parseBUUUID(c, reqID)
	if !ok {
		return
	}

	req, ok := bindUpdateBURequest(c, reqID)
	if !ok {
		return
	}

	_, errResp := h.Options.BUService.UpdateBU(c.Request.Context(), buUUID, converter.UpdateBUAPIToBUEntity(req))
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>bu: update business unit completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business unit updated successfully", nil)
}

func (h CoreHandlerRegistry) DeleteBUHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>bu: delete business unit started", reqID)

	buUUID, ok := parseBUUUID(c, reqID)
	if !ok {
		return
	}

	if errResp := h.Options.BUService.DeleteBU(c.Request.Context(), buUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>bu: delete business unit completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business unit deleted successfully", nil)
}
