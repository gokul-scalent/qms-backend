package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
)

const (
	gaugeMaxBodyBytes    = 64 * 1024
	gaugeMaxPage         = 100000
	gaugeMaxSearchLength = 100
	gaugeMaxFilters      = 10
	gaugeMaxFilterValues = 50
	gaugeMaxQueryJSON    = 4096
)

// Fields clients may filter and sort on (Requirements 5.4 and 5.5).
var (
	gaugeFilterFields = []string{"PlantID", "BuID", "GaugeType", "GaugeStatus", "GaugeLocation"}
	gaugeSortFields   = []string{"GaugeID", "GaugeDesc", "NextCalibrationDate", "CreatedAt"}
)

// gaugeValidationFailed responds 400 with field-level errors.
func gaugeValidationFailed(c *gin.Context, fieldErrors []apimodel.InvalidValidationError) {
	if len(fieldErrors) == 0 {
		fieldErrors = []apimodel.InvalidValidationError{{Field: "body", Msg: "invalid request body"}}
	}
	httpUtils.ValidationErrorResponse(c, fieldErrors, nil)
}

// gaugeFieldError builds a one-item field error list.
func gaugeFieldError(field, msg string) []apimodel.InvalidValidationError {
	return []apimodel.InvalidValidationError{{Field: field, Msg: msg}}
}

// checkGaugeMasterEnums re-checks every enum field against the allowed sets, so the rule
// does not depend on binding tags alone. It returns the first offending field.
func checkGaugeMasterEnums(req *coreAPIModel.GaugeMasterRequest) []apimodel.InvalidValidationError {
	checks := []struct {
		field    string
		value    string
		allowed  []string
		optional bool
	}{
		{"gaugeType", req.GaugeType, commonConstants.GaugeTypes, false},
		{"goNogo", req.GoNogo, commonConstants.GaugeYesNoValues, false},
		{"gaugeLocation", req.GaugeLocation, commonConstants.GaugeLocations, false},
		{"paymentConditions", req.PaymentConditions, commonConstants.GaugePaymentConditions, true},
		{"gaugeStatus", req.GaugeStatus, commonConstants.GaugeStatuses, false},
		{"maintenanceRequired", req.MaintenanceRequired, commonConstants.GaugeYesNoValues, false},
		{"newlyPurchased", req.NewlyPurchased, commonConstants.GaugeYesNoValues, false},
	}
	for _, ck := range checks {
		if ck.optional && ck.value == "" {
			continue
		}
		if !slices.Contains(ck.allowed, ck.value) {
			return gaugeFieldError(ck.field, ck.field+" has an invalid value")
		}
	}
	if !slices.Contains(commonConstants.GaugeCalibrationFrequencies, req.CalibrationFrequencyMonths) {
		return gaugeFieldError("calibrationFrequencyMonths", "calibrationFrequencyMonths must be one of 3, 6, 12, 18, 24")
	}
	return nil
}

// bindGaugeMasterRequest decodes and validates the body and converts it to an entity with
// the static actor set. It writes the 400 response and returns false when invalid.
// lastCalibrationDate is required when requireLastCalibration is true (update).
func bindGaugeMasterRequest(c *gin.Context, reqID string, requireLastCalibration bool) (entity.GaugeMaster, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, gaugeMaxBodyBytes)

	req := &coreAPIModel.GaugeMasterRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error("core>web>gauge: request validation failed", reqID)
		gaugeValidationFailed(c, validationErrors)
		return entity.GaugeMaster{}, false
	}

	if strings.TrimSpace(req.GaugeDesc) == "" {
		log.Error("core>web>gauge: gaugeDesc empty after trim", reqID)
		gaugeValidationFailed(c, gaugeFieldError("gaugeDesc", "gaugeDesc is required"))
		return entity.GaugeMaster{}, false
	}
	if errs := checkGaugeMasterEnums(req); errs != nil {
		log.Error("core>web>gauge: invalid enum value", reqID)
		gaugeValidationFailed(c, errs)
		return entity.GaugeMaster{}, false
	}
	if requireLastCalibration && strings.TrimSpace(req.LastCalibrationDate) == "" {
		log.Error("core>web>gauge: lastCalibrationDate missing", reqID)
		gaugeValidationFailed(c, gaugeFieldError("lastCalibrationDate", "lastCalibrationDate is required"))
		return entity.GaugeMaster{}, false
	}

	gauge, convErr := converter.GaugeMasterAPIToGaugeMasterEntity(req)
	if convErr != nil {
		log.Error("core>web>gauge: invalid date", reqID)
		field := "registrationDate"
		if strings.Contains(convErr.Error(), "lastCalibrationDate") {
			field = "lastCalibrationDate"
		}
		gaugeValidationFailed(c, gaugeFieldError(field, field+" must be a date in YYYY-MM-DD format"))
		return entity.GaugeMaster{}, false
	}

	// The acting user is never read from the request (D7, D16).
	gauge.ActorID = commonConstants.GaugeStaticUserID
	return gauge, true
}

// parseGaugeMasterUUID reads and validates the :uuid path parameter.
func parseGaugeMasterUUID(c *gin.Context, reqID string) (string, bool) {
	raw := strings.TrimSpace(c.Param("uuid"))
	parsed, err := uuid.Parse(raw)
	if err != nil {
		log.Error("core>web>gauge: invalid gauge uuid", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gauge uuid"), nil)
		return "", false
	}
	return parsed.String(), true
}

func (h CoreHandlerRegistry) CreateGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: create gauge started", reqID)

	gauge, ok := bindGaugeMasterRequest(c, reqID, false)
	if !ok {
		return
	}

	created, errResp := h.Options.GaugeMasterService.CreateGaugeMaster(c.Request.Context(), gauge)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gauge: create gauge completed", reqID)
	httpUtils.DataResponse(c, http.StatusCreated, "gauge created successfully", converter.GaugeMasterEntityToGaugeMasterAPIModelResponse(created))
}

func (h CoreHandlerRegistry) GetGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: get gauge started", reqID)

	gaugeUUID, ok := parseGaugeMasterUUID(c, reqID)
	if !ok {
		return
	}

	gauge, errResp := h.Options.GaugeMasterService.GetGaugeMasterByUUID(c.Request.Context(), gaugeUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gauge: get gauge completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge fetched successfully", converter.GaugeMasterEntityToGaugeMasterAPIModelResponse(gauge))
}

func (h CoreHandlerRegistry) UpdateGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: update gauge started", reqID)

	gaugeUUID, ok := parseGaugeMasterUUID(c, reqID)
	if !ok {
		return
	}

	gauge, ok := bindGaugeMasterRequest(c, reqID, true)
	if !ok {
		return
	}

	updated, errResp := h.Options.GaugeMasterService.UpdateGaugeMaster(c.Request.Context(), gaugeUUID, gauge)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gauge: update gauge completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge updated successfully", converter.GaugeMasterEntityToGaugeMasterAPIModelResponse(updated))
}

func (h CoreHandlerRegistry) DeleteGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: delete gauge started", reqID)

	gaugeUUID, ok := parseGaugeMasterUUID(c, reqID)
	if !ok {
		return
	}

	if errResp := h.Options.GaugeMasterService.DeleteGaugeMaster(c.Request.Context(), gaugeUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gauge: delete gauge completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge deleted successfully", nil)
}

func (h CoreHandlerRegistry) ListGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: gauge list started", reqID)

	queryParams := c.Request.URL.Query()

	pageNo := 1
	if pageStr := strings.TrimSpace(queryParams.Get("page")); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 || p > gaugeMaxPage {
			log.Error("core>web>gauge: invalid page", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid page"), nil)
			return
		}
		pageNo = p
	}

	search := strings.TrimSpace(queryParams.Get("search"))
	if utf8.RuneCountInString(search) > gaugeMaxSearchLength {
		log.Error("core>web>gauge: search too long", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("search is too long"), nil)
		return
	}

	filtersArray := []apimodel.Filter{}
	if raw := strings.TrimSpace(queryParams.Get("filtersJSON")); raw != "" {
		if len(raw) > gaugeMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}
		if err := json.Unmarshal([]byte(raw), &filtersArray); err != nil || len(filtersArray) > gaugeMaxFilters {
			log.Error("core>web>gauge: invalid filters", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}
		for _, f := range filtersArray {
			if !slices.Contains(gaugeFilterFields, f.Field) || len(f.FilterValues) > gaugeMaxFilterValues {
				log.Error("core>web>gauge: filter field not allowed", reqID)
				httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
				return
			}
		}
	}

	var sortOption apimodel.SortOption
	if raw := strings.TrimSpace(queryParams.Get("sortOptionJSON")); raw != "" {
		if len(raw) > gaugeMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sort option"), nil)
			return
		}
		if err := json.Unmarshal([]byte(raw), &sortOption); err != nil || !slices.Contains(gaugeSortFields, sortOption.SortBy) {
			log.Error("core>web>gauge: invalid sort option", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sort option"), nil)
			return
		}
	}

	filterEntity := converter.FilterAPIRequestToFilterEntity(apimodel.ListFiltersRequest{
		Page:         pageNo,
		Filters:      filtersArray,
		SortOption:   sortOption,
		SearchString: search,
	})

	totalRecords, gauges, errResp := h.Options.GaugeMasterService.ListGaugeMasters(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	items := make([]coreAPIModel.GaugeMasterListItem, 0, len(gauges))
	for _, g := range gauges {
		items = append(items, converter.GaugeMasterListItemEntityToGaugeMasterListItemAPIModel(g))
	}

	resp := coreAPIModel.GaugeMasterListResponse{
		TotalRecords:       totalRecords,
		NoOfRecordsPerPage: commonConstants.NO_OF_RECORDS_PER_PAGE,
		GaugeMasters:       items,
	}

	log.Info("core>web>gauge: gauge list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauges fetched successfully", resp)
}

// parsePositiveIDQuery reads an optional positive integer query parameter.
func parsePositiveIDQuery(raw string) (int64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 1 {
		return 0, false
	}
	return v, true
}

func (h CoreHandlerRegistry) ListGaugeMasterDropdownHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gauge: gauge dropdown started", reqID)

	queryParams := c.Request.URL.Query()
	var q entity.GaugeMasterDropdownQuery

	plantID, ok := parsePositiveIDQuery(queryParams.Get("plantId"))
	if !ok {
		log.Error("core>web>gauge: invalid plantId", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid plantId"), nil)
		return
	}
	buID, ok := parsePositiveIDQuery(queryParams.Get("buId"))
	if !ok {
		log.Error("core>web>gauge: invalid buId", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid buId"), nil)
		return
	}
	status := strings.TrimSpace(queryParams.Get("gaugeStatus"))
	if status != "" && !slices.Contains(commonConstants.GaugeStatuses, status) {
		log.Error("core>web>gauge: invalid gaugeStatus", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeStatus"), nil)
		return
	}
	search := strings.TrimSpace(queryParams.Get("q"))
	if utf8.RuneCountInString(search) > gaugeMaxSearchLength {
		log.Error("core>web>gauge: q too long", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("q is too long"), nil)
		return
	}

	q.PlantID, q.BuID, q.GaugeStatus, q.Search = plantID, buID, status, search

	items, errResp := h.Options.GaugeMasterService.ListGaugeMasterDropdown(c.Request.Context(), q)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gauge: gauge dropdown completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauges fetched successfully", converter.GaugeMasterDropdownItemsEntityToAPIModel(items))
}
