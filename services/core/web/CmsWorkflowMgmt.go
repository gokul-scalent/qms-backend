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

func (h CoreHandlerRegistry) CreateCmsWorkflowMgmtHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: create cms workflow mgmt started", reqID)

	cmsWorkflowMgmtRequest := &coreAPIModel.CmsWorkflowMgmt{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, cmsWorkflowMgmtRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	cmsWorkflowMgmtEntity := converter.CmsWorkflowMgmtAPIToCmsWorkflowMgmtEntity(cmsWorkflowMgmtRequest)

	cmsWorkflowMgmtID, errResp := h.Options.CmsWorkflowMgmtService.CreateCmsWorkflowMgmt(c.Request.Context(), cmsWorkflowMgmtEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cmsWorkflowMgmt: create cms workflow mgmt completed & cms workflow mgmt id is "+strconv.Itoa(cmsWorkflowMgmtID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "CmsWorkflowMgmt created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateCmsWorkflowMgmtHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: partial update cms workflow mgmt started", reqID)

	cmsWorkflowMgmtIDStr := c.Param("id")
	cmsWorkflowMgmtIDStr = strings.TrimSpace(cmsWorkflowMgmtIDStr)

	cmsWorkflowMgmtID, err := strconv.Atoi(cmsWorkflowMgmtIDStr)
	if err != nil {
		log.Error("invalid cmsWorkflowMgmt id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cmsWorkflowMgmt id"), nil)
		return
	}

	log.Info("core>web>cmsWorkflowMgmt: partial cms workflow mgmt update started for cms workflow mgmt id "+cmsWorkflowMgmtIDStr, reqID)

	cmsWorkflowMgmtRequest := &coreAPIModel.UpdateCmsWorkflowMgmtRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, cmsWorkflowMgmtRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	cmsWorkflowMgmtEntity := converter.UpdateCmsWorkflowMgmtAPIRequestToCmsWorkflowMgmtEntity(cmsWorkflowMgmtRequest)
	cmsWorkflowMgmtEntity.ID = cmsWorkflowMgmtID

	errResp := h.Options.CmsWorkflowMgmtService.PartialUpdateCmsWorkflowMgmt(c.Request.Context(), cmsWorkflowMgmtEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cmsWorkflowMgmt: partial update cms workflow mgmt completed successfully for cms workflow mgmt id "+cmsWorkflowMgmtIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update cms workflow mgmt completed successfully", nil)
}

func (h CoreHandlerRegistry) GetCmsWorkflowMgmtbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: get cms workflow mgmt started", reqID)

	cmsWorkflowMgmtIDstr := c.Param("id")
	cmsWorkflowMgmtIDstr = strings.TrimSpace(cmsWorkflowMgmtIDstr)

	cmsWorkflowMgmtID, err := strconv.Atoi(cmsWorkflowMgmtIDstr)
	if err != nil {
		log.Error("invalid cmsWorkflowMgmt id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cmsWorkflowMgmt id"), nil)
		return
	}

	log.Info("core>web>cmsWorkflowMgmt:get cms workflow mgmt started for cms workflow mgmt id "+cmsWorkflowMgmtIDstr, reqID)

	cmsWorkflowMgmt, errResp := h.Options.CmsWorkflowMgmtService.GetCmsWorkflowMgmtbyID(c.Request.Context(), cmsWorkflowMgmtID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cmsWorkflowMgmtResponse := converter.CmsWorkflowMgmtEntityToCmsWorkflowMgmtAPIModelResponse(cmsWorkflowMgmt)

	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt fetched successfully for cms workflow mgmt id "+strconv.Itoa(cmsWorkflowMgmtID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cms workflow mgmt fetched successfully", cmsWorkflowMgmtResponse)
}

func (h CoreHandlerRegistry) ListCmsWorkflowMgmtHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt list started", reqID)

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

	totalRecords, cmsWorkflowMgmtsEntity, errResp := h.Options.CmsWorkflowMgmtService.ListCmsWorkflowMgmt(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cmsWorkflowMgmtsListResponse := []coreAPIModel.CmsWorkflowMgmtResponse{}

	for _, cmsWorkflowMgmtEntity := range cmsWorkflowMgmtsEntity {
		cmsWorkflowMgmtresponse := converter.CmsWorkflowMgmtEntityToCmsWorkflowMgmtAPIModelResponse(cmsWorkflowMgmtEntity)
		cmsWorkflowMgmtsListResponse = append(cmsWorkflowMgmtsListResponse, cmsWorkflowMgmtresponse)
	}

	var cmsWorkflowMgmtResponse coreAPIModel.CmsWorkflowMgmtListResponse
	cmsWorkflowMgmtResponse.TotalRecords = totalRecords
	cmsWorkflowMgmtResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	cmsWorkflowMgmtResponse.CmsWorkflowMgmt = cmsWorkflowMgmtsListResponse

	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cms workflow mgmts fetched successfully", cmsWorkflowMgmtResponse)
}
