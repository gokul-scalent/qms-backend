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

func (h CoreHandlerRegistry) CreateModuleHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>module: create module started", reqID)

	moduleRequest := &coreAPIModel.Module{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, moduleRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	moduleEntity := converter.ModuleAPIToModuleEntity(moduleRequest)

	moduleID, errResp := h.Options.ModuleService.CreateModule(c.Request.Context(), moduleEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>module: create module completed & module id is "+strconv.Itoa(moduleID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Module created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateModuleHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>module: partial update module started", reqID)

	moduleIDStr := c.Param("id")
	moduleIDStr = strings.TrimSpace(moduleIDStr)

	moduleID, err := strconv.Atoi(moduleIDStr)
	if err != nil {
		log.Error("invalid module id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid module id"), nil)
		return
	}

	log.Info("core>web>module: partial module update started for module id "+moduleIDStr, reqID)

	moduleRequest := &coreAPIModel.UpdateModuleRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, moduleRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	moduleEntity := converter.UpdateModuleAPIRequestToModuleEntity(moduleRequest)
	moduleEntity.ID = moduleID

	errResp := h.Options.ModuleService.PartialUpdateModule(c.Request.Context(), moduleEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>module: partial update module completed successfully for module id "+moduleIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update module completed successfully", nil)
}

func (h CoreHandlerRegistry) GetModulebyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>module: get module started", reqID)

	moduleIDstr := c.Param("id")
	moduleIDstr = strings.TrimSpace(moduleIDstr)

	moduleID, err := strconv.Atoi(moduleIDstr)
	if err != nil {
		log.Error("invalid module id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid module id"), nil)
		return
	}

	log.Info("core>web>module:get module started for module id "+moduleIDstr, reqID)

	module, errResp := h.Options.ModuleService.GetModulebyID(c.Request.Context(), moduleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	moduleResponse := converter.ModuleEntityToModuleAPIModelResponse(module)

	log.Info("core>web>module: module fetched successfully for module id "+strconv.Itoa(moduleID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "module fetched successfully", moduleResponse)
}

func (h CoreHandlerRegistry) ListModuleHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>module: module list started", reqID)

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

	totalRecords, modulesEntity, errResp := h.Options.ModuleService.ListModule(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	modulesListResponse := []coreAPIModel.ModuleResponse{}

	for _, moduleEntity := range modulesEntity {
		moduleresponse := converter.ModuleEntityToModuleAPIModelResponse(moduleEntity)
		modulesListResponse = append(modulesListResponse, moduleresponse)
	}

	var moduleResponse coreAPIModel.ModuleListResponse
	moduleResponse.TotalRecords = totalRecords
	moduleResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	moduleResponse.Module = modulesListResponse

	log.Info("core>web>module: module list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "modules fetched successfully", moduleResponse)
}
