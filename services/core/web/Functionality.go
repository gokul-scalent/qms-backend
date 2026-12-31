package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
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

func (h CoreHandlerRegistry) CreateFunctionalityHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>functionality: create functionality started", reqID)

	functionalityRequest := &coreAPIModel.Functionality{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, functionalityRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	functionalityEntity := converter.FunctionalityAPIToFunctionalityEntity(functionalityRequest)

	functionalityID, errResp := h.Options.FunctionalityService.CreateFunctionality(c.Request.Context(), functionalityEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>functionality: create functionality completed & functionality id is "+strconv.Itoa(functionalityID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Functionality created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateFunctionalityHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>functionality: partial update functionality started", reqID)

	functionalityIDStr := c.Param("id")
	functionalityIDStr = strings.TrimSpace(functionalityIDStr)

	functionalityID, err := strconv.Atoi(functionalityIDStr)
	if err != nil {
		log.Error("invalid functionality id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid functionality id"), nil)
		return
	}

	log.Info("core>web>functionality: partial functionality update started for functionality id "+functionalityIDStr, reqID)

	functionalityRequest := &coreAPIModel.UpdateFunctionalityRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, functionalityRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	functionalityEntity := converter.UpdateFunctionalityAPIRequestToFunctionalityEntity(functionalityRequest)
	functionalityEntity.ID = functionalityID

	errResp := h.Options.FunctionalityService.PartialUpdateFunctionality(c.Request.Context(), functionalityEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>functionality: partial update functionality completed successfully for functionality id "+functionalityIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update functionality completed successfully", nil)
}

func (h CoreHandlerRegistry) GetFunctionalitybyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>functionality: get functionality started", reqID)

	functionalityIDstr := c.Param("id")
	functionalityIDstr = strings.TrimSpace(functionalityIDstr)

	functionalityID, err := strconv.Atoi(functionalityIDstr)
	if err != nil {
		log.Error("invalid functionality id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid functionality id"), nil)
		return
	}

	log.Info("core>web>functionality:get functionality started for functionality id "+functionalityIDstr, reqID)

	functionality, errResp := h.Options.FunctionalityService.GetFunctionalitybyID(c.Request.Context(), functionalityID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	functionalityResponse := converter.FunctionalityEntityToFunctionalityAPIModelResponse(functionality)

	log.Info("core>web>functionality: functionality fetched successfully for functionality id "+strconv.Itoa(functionalityID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "functionality fetched successfully", functionalityResponse)
}

func (h CoreHandlerRegistry) ListFunctionalityHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>functionality: functionality list started", reqID)

	listFiltersRequest := apimodel.ListFiltersRequest{}

	queryParams := c.Request.URL.Query()

	paramPageValue := queryParams.Get("page")
	pageNo, _ := strconv.Atoi(paramPageValue)

	paramFilterVAlue := queryParams.Get("filtersJSON")
	var filtersArray []apimodel.Filter
	json.Unmarshal([]byte(paramFilterVAlue), &filtersArray)

	paramSortOptionVAlue := queryParams.Get("sortOptionJSON")
	var sortOption apimodel.SortOption
	json.Unmarshal([]byte(paramSortOptionVAlue), &sortOption)

	listFiltersRequest.Page = pageNo
	listFiltersRequest.Filters = filtersArray
	listFiltersRequest.SortOption = sortOption

	filterEntity := converter.FilterAPIRequestToFilterEntity(listFiltersRequest)

	totalRecords, functionalitysEntity, errResp := h.Options.FunctionalityService.ListFunctionality(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	functionalitysListResponse := []coreAPIModel.FunctionalityResponse{}

	for _, functionalityEntity := range functionalitysEntity {
		functionalityresponse := converter.FunctionalityEntityToFunctionalityAPIModelResponse(functionalityEntity)
		functionalitysListResponse = append(functionalitysListResponse, functionalityresponse)
	}

	var functionalityResponse coreAPIModel.FunctionalityListResponse
	functionalityResponse.TotalRecords = totalRecords
	functionalityResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	functionalityResponse.Functionality = functionalitysListResponse

	log.Info("core>web>functionality: functionality list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "functionalitys fetched successfully", functionalityResponse)
}
