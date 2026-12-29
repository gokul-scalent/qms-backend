
package web

import (
	"net/http"
	"encoding/json"
	"strconv"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	
)



func (h CoreHandlerRegistry) CreateGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: create gauge master started", reqID)

	gaugeMasterRequest := &coreAPIModel.GaugeMaster{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMasterEntity := converter.GaugeMasterAPIToGaugeMasterEntity(gaugeMasterRequest)

	gaugeMasterID,errResp := h.Options.GaugeMasterService.CreateGaugeMaster(c.Request.Context(), gaugeMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}


	log.Info("core>web>gaugeMaster: create gauge master completed & gauge master id is "+strconv.Itoa(gaugeMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "GaugeMaster created successfully", nil)
}




func (h CoreHandlerRegistry) PartialUpdateGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: partial update gauge master started", reqID)

	gaugeMasterIDStr := c.Param("id")
	gaugeMasterIDStr = strings.TrimSpace(gaugeMasterIDStr)

	gaugeMasterID, err := strconv.Atoi(gaugeMasterIDStr)
	if err != nil {
		log.Error("invalid gaugeMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaster id"), nil)
		return
	}

	log.Info("core>web>gaugeMaster: partial gauge master update started for gauge master id "+gaugeMasterIDStr, reqID)

	gaugeMasterRequest := &coreAPIModel.UpdateGaugeMasterRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMasterEntity := converter.UpdateGaugeMasterAPIRequestToGaugeMasterEntity(gaugeMasterRequest)
	gaugeMasterEntity.ID = gaugeMasterID

	errResp := h.Options.GaugeMasterService.PartialUpdateGaugeMaster(c.Request.Context(), gaugeMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}


	log.Info("core>web>gaugeMaster: partial update gauge master completed successfully for gauge master id "+gaugeMasterIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update gauge master completed successfully", nil)
}




func (h CoreHandlerRegistry) UpdateGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: update gauge master started ", reqID)

	gaugeMasterIDStr := c.Param("id")
	gaugeMasterIDStr = strings.TrimSpace(gaugeMasterIDStr)

	gaugeMasterID, err := strconv.Atoi(gaugeMasterIDStr)
	if err != nil {
		log.Error("invalid gaugeMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaster id"), nil)
		return
	}

	log.Info("core>web>gaugeMaster: gauge master update started for gauge master id "+gaugeMasterIDStr, reqID)

	gaugeMasterRequest := &coreAPIModel.GaugeMaster{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMasterEntity := converter.GaugeMasterAPIToGaugeMasterEntity(gaugeMasterRequest)
	gaugeMasterEntity.ID = gaugeMasterID

	errResp := h.Options.GaugeMasterService.UpdateGaugeMaster(c.Request.Context(), gaugeMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaster: update gauge master completed successfully for gauge master id "+gaugeMasterIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "web: update gauge master completed successfully", nil)
}




func (h CoreHandlerRegistry) DeleteGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: delete gauge master started", reqID)

	gaugeMasterIDstr := c.Param("id")
	gaugeMasterIDstr = strings.TrimSpace(gaugeMasterIDstr)

	gaugeMasterID, err := strconv.Atoi(gaugeMasterIDstr)
	if err != nil {
		log.Error("invalid gaugeMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaster id"), nil)
		return
	}

	log.Info("core>web>gaugeMaster: delete gauge master started for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)

	errResp := h.Options.GaugeMasterService.DeleteGaugeMaster(c.Request.Context(), gaugeMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaster: delete gauge master completed for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge master deleted successfully", nil)
}




func (h CoreHandlerRegistry) GetGaugeMasterbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: get gauge master started", reqID)

	gaugeMasterIDstr := c.Param("id")
	gaugeMasterIDstr = strings.TrimSpace(gaugeMasterIDstr)

	gaugeMasterID, err := strconv.Atoi(gaugeMasterIDstr)
	if err != nil {
		log.Error("invalid gaugeMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaster id"), nil)
		return
	}

	log.Info("core>web>gaugeMaster:get gauge master started for gauge master id "+gaugeMasterIDstr, reqID)

	gaugeMaster, errResp := h.Options.GaugeMasterService.GetGaugeMasterbyID(c.Request.Context(), gaugeMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	gaugeMasterResponse := converter.GaugeMasterEntityToGaugeMasterAPIModelResponse(gaugeMaster)

	log.Info("core>web>gaugeMaster: gauge master fetched successfully for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge master fetched successfully", gaugeMasterResponse)
}




func (h CoreHandlerRegistry) ListGaugeMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaster: gauge master list started", reqID)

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

	totalRecords, gaugeMastersEntity, errResp := h.Options.GaugeMasterService.ListGaugeMaster(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	gaugeMastersListResponse := []coreAPIModel.GaugeMasterResponse{}

	for _, gaugeMasterEntity := range gaugeMastersEntity {
		gaugeMasterresponse := converter.GaugeMasterEntityToGaugeMasterAPIModelResponse(gaugeMasterEntity)
		gaugeMastersListResponse = append(gaugeMastersListResponse, gaugeMasterresponse)
	}

	var gaugeMasterResponse coreAPIModel.GaugeMasterListResponse
    gaugeMasterResponse.TotalRecords=totalRecords
	gaugeMasterResponse.NoOfRecordsPerPage=commonConstants.NO_OF_RECORDS_PER_PAGE
	gaugeMasterResponse.GaugeMaster=gaugeMastersListResponse


	log.Info("core>web>gaugeMaster: gauge master list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge masters fetched successfully", gaugeMasterResponse)
}

