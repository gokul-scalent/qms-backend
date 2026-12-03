package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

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
	plantMaxBodyBytes    = 64 * 1024
	plantMaxPage         = 100000
	plantMaxSearchLength = 100
	plantMaxFilters      = 10
	plantMaxQueryJSON    = 4096
)

// plantValidationFailed responds 400 with field-level errors.
func plantValidationFailed(c *gin.Context, fieldErrors []apimodel.InvalidValidationError) {
	if fieldErrors == nil {
		fieldErrors = []apimodel.InvalidValidationError{}
	}
	httpUtils.ValidationErrorResponse(c, fieldErrors, nil)
}

// bindPlantRequest decodes the body, then re-checks required fields after trimming.
// It writes the 400 response and returns false when the request is invalid.
func bindPlantRequest(c *gin.Context, reqID string) (*coreAPIModel.PlantRequest, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, plantMaxBodyBytes)

	req := &coreAPIModel.PlantRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error("core>web>plant: request validation failed", reqID)
		plantValidationFailed(c, validationErrors)
		return nil, false
	}

	var missing []apimodel.InvalidValidationError
	if strings.TrimSpace(req.PlantCode) == "" {
		missing = append(missing, apimodel.InvalidValidationError{Field: "plantCode", Msg: "plantCode is required"})
	}
	if strings.TrimSpace(req.PlantName) == "" {
		missing = append(missing, apimodel.InvalidValidationError{Field: "plantName", Msg: "plantName is required"})
	}
	if len(missing) > 0 {
		log.Error("core>web>plant: required fields empty after trim", reqID)
		plantValidationFailed(c, missing)
		return nil, false
	}
	return req, true
}

// parsePlantUUID reads and validates the :uuid path parameter.
func parsePlantUUID(c *gin.Context, reqID string) (string, bool) {
	raw := strings.TrimSpace(c.Param("uuid"))
	if _, err := uuid.Parse(raw); err != nil {
		log.Error("core>web>plant: invalid plant uuid", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid plant uuid"), nil)
		return "", false
	}
	return raw, true
}

func (h CoreHandlerRegistry) CreatePlantHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>plant: create plant started", reqID)

	req, ok := bindPlantRequest(c, reqID)
	if !ok {
		return
	}

	plant, errResp := h.Options.PlantService.CreatePlant(c.Request.Context(), converter.PlantAPIToPlantEntity(req))
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>plant: create plant completed", reqID)
	httpUtils.DataResponse(c, http.StatusCreated, "plant created successfully", converter.PlantEntityToPlantAPIModelResponse(plant))
}

func (h CoreHandlerRegistry) GetPlantByUUIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>plant: get plant started", reqID)

	plantUUID, ok := parsePlantUUID(c, reqID)
	if !ok {
		return
	}

	plant, errResp := h.Options.PlantService.GetPlantByUUID(c.Request.Context(), plantUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>plant: get plant completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "plant fetched successfully", converter.PlantEntityToPlantAPIModelResponse(plant))
}

func (h CoreHandlerRegistry) ListPlantHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>plant: plant list started", reqID)

	queryParams := c.Request.URL.Query()

	pageNo := 1
	if pageStr := strings.TrimSpace(queryParams.Get("page")); pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 || p > plantMaxPage {
			log.Error("core>web>plant: invalid page", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid page"), nil)
			return
		}
		pageNo = p
	}

	search := strings.TrimSpace(queryParams.Get("search"))
	if utf8.RuneCountInString(search) > plantMaxSearchLength {
		log.Error("core>web>plant: search too long", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("search is too long"), nil)
		return
	}

	filtersArray := []apimodel.Filter{}
	if raw := strings.TrimSpace(queryParams.Get("filtersJSON")); raw != "" {
		if len(raw) > plantMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}
		if err := json.Unmarshal([]byte(raw), &filtersArray); err != nil || len(filtersArray) > plantMaxFilters {
			log.Error("core>web>plant: invalid filters", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filters"), nil)
			return
		}
	}

	var sortOption apimodel.SortOption
	if raw := strings.TrimSpace(queryParams.Get("sortOptionJSON")); raw != "" {
		if len(raw) > plantMaxQueryJSON {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sort option"), nil)
			return
		}
		if err := json.Unmarshal([]byte(raw), &sortOption); err != nil {
			log.Error("core>web>plant: invalid sort option", reqID)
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

	totalRecords, plants, errResp := h.Options.PlantService.ListPlants(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	items := make([]coreAPIModel.PlantResponse, 0, len(plants))
	for _, p := range plants {
		items = append(items, converter.PlantEntityToPlantAPIModelResponse(p))
	}

	resp := coreAPIModel.PlantListResponse{
		TotalRecords:       totalRecords,
		NoOfRecordsPerPage: commonConstants.NO_OF_RECORDS_PER_PAGE,
		Plants:             items,
	}

	log.Info("core>web>plant: plant list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "plants fetched successfully", resp)
}

func (h CoreHandlerRegistry) UpdatePlantHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>plant: update plant started", reqID)

	plantUUID, ok := parsePlantUUID(c, reqID)
	if !ok {
		return
	}

	req, ok := bindPlantRequest(c, reqID)
	if !ok {
		return
	}

	plant, errResp := h.Options.PlantService.UpdatePlant(c.Request.Context(), plantUUID, converter.PlantAPIToPlantEntity(req))
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>plant: update plant completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "plant updated successfully", converter.PlantEntityToPlantAPIModelResponse(plant))
}

func (h CoreHandlerRegistry) DeletePlantHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>plant: delete plant started", reqID)

	plantUUID, ok := parsePlantUUID(c, reqID)
	if !ok {
		return
	}

	if errResp := h.Options.PlantService.DeletePlant(c.Request.Context(), plantUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>plant: delete plant completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "plant deleted successfully", nil)
}
