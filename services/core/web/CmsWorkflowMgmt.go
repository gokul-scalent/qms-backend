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
	log.Info("core>web>cmsWorkflowMgmt: partial update started", reqID)

	cmsWorkflowMgmtUUID := strings.TrimSpace(c.Param("uuid"))

	if cmsWorkflowMgmtUUID == "" {
		log.Error("invalid cms workflow mgmt uuid", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cms workflow mgmt uuid"), nil)
		return
	}

	cmsWorkflowMgmtRequest := &coreAPIModel.UpdateCmsWorkflowMgmtRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, cmsWorkflowMgmtRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	cmsWorkflowMgmtEntity := converter.UpdateCmsWorkflowMgmtAPIRequestToCmsWorkflowMgmtEntity(cmsWorkflowMgmtRequest)
	cmsWorkflowMgmtEntity.UUID = cmsWorkflowMgmtUUID

	errResp := h.Options.CmsWorkflowMgmtService.PartialUpdateCmsWorkflowMgmt(c.Request.Context(), cmsWorkflowMgmtEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cmsWorkflowMgmt: partial update completed successfully", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update cms workflow mgmt completed successfully", nil)
}

func (h CoreHandlerRegistry) GetCmsWorkflowMgmtbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: get cms workflow mgmt started", reqID)

	uuidstr := c.Param("uuid")
	uuid := strings.TrimSpace(uuidstr)

	cmsWorkflowMgmt, errResp := h.Options.CmsWorkflowMgmtService.GetCmsWorkflowMgmtbyUUID(c.Request.Context(), uuid)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cmsWorkflowMgmtResponse := converter.CmsWorkflowMgmtEntityToCmsWorkflowMgmtAPIModelResponse(cmsWorkflowMgmt)

	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt fetched successfully for cms workflow mgmt id "+uuid, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cms workflow mgmt fetched successfully", cmsWorkflowMgmtResponse)
}

func (h CoreHandlerRegistry) ListCmsWorkflowMgmtHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt list started", reqID)

	listFiltersRequest := apimodel.ListFiltersRequest{}

	queryParams := c.Request.URL.Query()

	pageNo, _ := strconv.Atoi(queryParams.Get("page"))

	var filtersArray []apimodel.Filter
	if err := json.Unmarshal([]byte(queryParams.Get("filtersJSON")), &filtersArray); err != nil {
		log.Error("invalid filtersJSON: "+err.Error(), reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid filtersJSON"), nil)
		return
	}

	var sortOption apimodel.SortOption
	if err := json.Unmarshal([]byte(queryParams.Get("sortOptionJSON")), &sortOption); err != nil {
		log.Error("invalid sortOptionJSON: "+err.Error(), reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid sortOptionJSON"), nil)
		return
	}

	module := strings.TrimSpace(queryParams.Get("module"))
	if module == "" {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("module is required"), nil)
		return
	}

	listFiltersRequest.Page = pageNo
	listFiltersRequest.Filters = filtersArray
	listFiltersRequest.SortOption = sortOption

	filterEntity := converter.FilterAPIRequestToFilterEntity(listFiltersRequest)

	totalRecords, cmsWorkflowMgmtsEntity, errResp := h.Options.CmsWorkflowMgmtService.ListCmsWorkflowMgmt(c.Request.Context(), &filterEntity, module)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cmsWorkflowMgmtsListResponse := []coreAPIModel.CmsWorkflowMgmtResponse{}

	for _, cmsWorkflowMgmtEntity := range cmsWorkflowMgmtsEntity {
		response := converter.CmsWorkflowMgmtEntityToCmsWorkflowMgmtAPIModelResponse(cmsWorkflowMgmtEntity)
		cmsWorkflowMgmtsListResponse = append(cmsWorkflowMgmtsListResponse, response)
	}

	var response coreAPIModel.CmsWorkflowMgmtListResponse
	response.TotalRecords = totalRecords
	response.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	response.CmsWorkflowMgmt = cmsWorkflowMgmtsListResponse

	log.Info("core>web>cmsWorkflowMgmt: cms workflow mgmt list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cms workflow mgmts fetched successfully", response)
}
