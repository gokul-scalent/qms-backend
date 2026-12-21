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

func (h CoreHandlerRegistry) CreatePpapMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapMaster: create ppap master started", reqID)

	ppapMasterRequest := &coreAPIModel.PpapMaster{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, ppapMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	ppapMasterEntity := converter.PpapMasterAPIToPpapMasterEntity(ppapMasterRequest)

	ppapMasterID, errResp := h.Options.PpapMasterService.CreatePpapMaster(c.Request.Context(), ppapMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapMaster: create ppap master completed & ppap master id is "+strconv.Itoa(ppapMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "PpapMaster created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdatePpapMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapMaster: partial update ppap master started", reqID)

	ppapMasterIDStr := c.Param("id")
	ppapMasterIDStr = strings.TrimSpace(ppapMasterIDStr)

	if ppapMasterIDStr == "" {
		log.Error("invalid ppapMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapMaster id"), nil)
		return
	}

	log.Info("core>web>ppapMaster: partial ppap master update started for ppap master id "+ppapMasterIDStr, reqID)

	ppapMasterRequest := &coreAPIModel.UpdatePpapMasterRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, ppapMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	ppapMasterEntity := converter.UpdatePpapMasterAPIRequestToPpapMasterEntity(ppapMasterRequest)
	ppapMasterEntity.UUID = ppapMasterIDStr

	errResp := h.Options.PpapMasterService.PartialUpdatePpapMaster(c.Request.Context(), ppapMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapMaster: partial update ppap master completed successfully for ppap master id "+ppapMasterIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update ppap master completed successfully", nil)
}

func (h CoreHandlerRegistry) DeletePpapMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapMaster: delete ppap master started", reqID)

	ppapMasterIDstr := c.Param("id")
	ppapMasterIDstr = strings.TrimSpace(ppapMasterIDstr)

	if ppapMasterIDstr == "" {
		log.Error("invalid ppapMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapMaster id"), nil)
		return
	}

	log.Info("core>web>ppapMaster: delete ppap master started for ppap master id "+ppapMasterIDstr, reqID)

	errResp := h.Options.PpapMasterService.DeletePpapMaster(c.Request.Context(), ppapMasterIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapMaster: delete ppap master completed for ppap master id "+ppapMasterIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap master deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetPpapMasterbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapMaster: get ppap master started", reqID)

	ppapMasterIDstr := c.Param("id")
	ppapMasterIDstr = strings.TrimSpace(ppapMasterIDstr)

	if ppapMasterIDstr == "" {
		log.Error("invalid ppapMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapMaster id"), nil)
		return
	}

	log.Info("core>web>ppapMaster:get ppap master started for ppap master id "+ppapMasterIDstr, reqID)

	ppapMaster, errResp := h.Options.PpapMasterService.GetPpapMasterbyID(c.Request.Context(), ppapMasterIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	ppapMasterResponse := converter.PpapMasterEntityToPpapMasterAPIModelResponse(ppapMaster)

	log.Info("core>web>ppapMaster: ppap master fetched successfully for ppap master id "+ppapMasterIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap master fetched successfully", ppapMasterResponse)
}

func (h CoreHandlerRegistry) ListPpapMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapMaster: ppap master list started", reqID)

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

	totalRecords, ppapMastersEntity, errResp := h.Options.PpapMasterService.ListPpapMaster(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	ppapMastersListResponse := []coreAPIModel.PpapMasterResponse{}

	for _, ppapMasterEntity := range ppapMastersEntity {
		ppapMasterresponse := converter.PpapMasterEntityToPpapMasterAPIModelResponse(ppapMasterEntity)
		ppapMastersListResponse = append(ppapMastersListResponse, ppapMasterresponse)
	}

	var ppapMasterResponse coreAPIModel.PpapMasterListResponse
	ppapMasterResponse.TotalRecords = totalRecords
	ppapMasterResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	ppapMasterResponse.PpapMaster = ppapMastersListResponse

	log.Info("core>web>ppapMaster: ppap master list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap masters fetched successfully", ppapMasterResponse)
}
