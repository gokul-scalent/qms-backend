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

func (h CoreHandlerRegistry) CreateBusinessUnitHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnit: create business unit started", reqID)

	businessUnitRequest := &coreAPIModel.BusinessUnit{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, businessUnitRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	businessUnitEntity := converter.BusinessUnitAPIToBusinessUnitEntity(businessUnitRequest)

	businessUnitID, errResp := h.Options.BusinessUnitService.CreateBusinessUnit(c.Request.Context(), businessUnitEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>businessUnit: create business unit completed & business unit id is "+strconv.Itoa(businessUnitID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "BusinessUnit created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateBusinessUnitHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnit: partial update business unit started", reqID)

	businessUnitIDStr := c.Param("id")
	businessUnitIDStr = strings.TrimSpace(businessUnitIDStr)

	businessUnitID, err := strconv.Atoi(businessUnitIDStr)
	if err != nil {
		log.Error("invalid businessUnit id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid businessUnit id"), nil)
		return
	}

	log.Info("core>web>businessUnit: partial business unit update started for business unit id "+businessUnitIDStr, reqID)

	businessUnitRequest := &coreAPIModel.UpdateBusinessUnitRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, businessUnitRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	businessUnitEntity := converter.UpdateBusinessUnitAPIRequestToBusinessUnitEntity(businessUnitRequest)
	businessUnitEntity.ID = int64(businessUnitID)

	errResp := h.Options.BusinessUnitService.PartialUpdateBusinessUnit(c.Request.Context(), businessUnitEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>businessUnit: partial update business unit completed successfully for business unit id "+businessUnitIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update business unit completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteBusinessUnitHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnit: delete business unit started", reqID)

	businessUnitIDstr := c.Param("id")
	businessUnitIDstr = strings.TrimSpace(businessUnitIDstr)

	businessUnitID, err := strconv.Atoi(businessUnitIDstr)
	if err != nil {
		log.Error("invalid businessUnit id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid businessUnit id"), nil)
		return
	}

	log.Info("core>web>businessUnit: delete business unit started for business unit id "+strconv.Itoa(businessUnitID), reqID)

	errResp := h.Options.BusinessUnitService.DeleteBusinessUnit(c.Request.Context(), businessUnitID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>businessUnit: delete business unit completed for business unit id "+strconv.Itoa(businessUnitID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business unit deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetBusinessUnitbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnit: get business unit started", reqID)

	businessUnitIDstr := c.Param("id")
	businessUnitIDstr = strings.TrimSpace(businessUnitIDstr)

	businessUnitID, err := strconv.Atoi(businessUnitIDstr)
	if err != nil {
		log.Error("invalid businessUnit id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid businessUnit id"), nil)
		return
	}

	log.Info("core>web>businessUnit:get business unit started for business unit id "+businessUnitIDstr, reqID)

	businessUnit, errResp := h.Options.BusinessUnitService.GetBusinessUnitbyID(c.Request.Context(), businessUnitID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	businessUnitResponse := converter.BusinessUnitEntityToBusinessUnitAPIModelResponse(businessUnit)

	log.Info("core>web>businessUnit: business unit fetched successfully for business unit id "+strconv.Itoa(businessUnitID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business unit fetched successfully", businessUnitResponse)
}

func (h CoreHandlerRegistry) ListBusinessUnitHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnit: business unit list started", reqID)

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

	totalRecords, businessUnitsEntity, errResp := h.Options.BusinessUnitService.ListBusinessUnit(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	businessUnitsListResponse := []coreAPIModel.BusinessUnitResponse{}

	for _, businessUnitEntity := range businessUnitsEntity {
		businessUnitresponse := converter.BusinessUnitEntityToBusinessUnitAPIModelResponse(businessUnitEntity)
		businessUnitsListResponse = append(businessUnitsListResponse, businessUnitresponse)
	}

	var businessUnitResponse coreAPIModel.BusinessUnitListResponse
	businessUnitResponse.TotalRecords = totalRecords
	businessUnitResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	businessUnitResponse.BusinessUnit = businessUnitsListResponse

	log.Info("core>web>businessUnit: business unit list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "business units fetched successfully", businessUnitResponse)
}
