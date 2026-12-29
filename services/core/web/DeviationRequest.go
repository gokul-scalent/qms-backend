package web

import (
	"encoding/json"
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
	"net/http"
	"strconv"
	"strings"
)

func (h CoreHandlerRegistry) CreateDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: create deviation request started", reqID)

	deviationRequestRequest := &coreAPIModel.DeviationRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, deviationRequestRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	deviationRequestEntity := converter.DeviationRequestAPIToDeviationRequestEntity(deviationRequestRequest)

	deviationRequestID, errResp := h.Options.DeviationRequestService.CreateDeviationRequest(c.Request.Context(), deviationRequestEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationRequest: create deviation request completed & deviation request id is "+strconv.Itoa(deviationRequestID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "DeviationRequest created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: partial update deviation request started", reqID)

	deviationRequestIDStr := c.Param("id")
	deviationRequestIDStr = strings.TrimSpace(deviationRequestIDStr)

	deviationRequestID, err := strconv.Atoi(deviationRequestIDStr)
	if err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	log.Info("core>web>deviationRequest: partial deviation request update started for deviation request id "+deviationRequestIDStr, reqID)

	deviationRequestRequest := &coreAPIModel.UpdateDeviationRequestRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, deviationRequestRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	deviationRequestEntity := converter.UpdateDeviationRequestAPIRequestToDeviationRequestEntity(deviationRequestRequest)
	deviationRequestEntity.ID = deviationRequestID

	errResp := h.Options.DeviationRequestService.PartialUpdateDeviationRequest(c.Request.Context(), deviationRequestEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationRequest: partial update deviation request completed successfully for deviation request id "+deviationRequestIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update deviation request completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: delete deviation request started", reqID)

	deviationRequestIDstr := c.Param("id")
	deviationRequestIDstr = strings.TrimSpace(deviationRequestIDstr)

	deviationRequestID, err := strconv.Atoi(deviationRequestIDstr)
	if err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	log.Info("core>web>deviationRequest: delete deviation request started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	errResp := h.Options.DeviationRequestService.DeleteDeviationRequest(c.Request.Context(), deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>deviationRequest: delete deviation request completed for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation request deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetDeviationRequestbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: get deviation request started", reqID)

	deviationRequestIDstr := c.Param("id")
	deviationRequestIDstr = strings.TrimSpace(deviationRequestIDstr)

	deviationRequestID, err := strconv.Atoi(deviationRequestIDstr)
	if err != nil {
		log.Error("invalid deviationRequest id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid deviationRequest id"), nil)
		return
	}

	log.Info("core>web>deviationRequest:get deviation request started for deviation request id "+deviationRequestIDstr, reqID)

	deviationRequest, errResp := h.Options.DeviationRequestService.GetDeviationRequestbyID(c.Request.Context(), deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	deviationRequestResponse := converter.DeviationRequestEntityToDeviationRequestAPIModelResponse(deviationRequest)

	log.Info("core>web>deviationRequest: deviation request fetched successfully for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation request fetched successfully", deviationRequestResponse)
}

func (h CoreHandlerRegistry) ListDeviationRequestHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>deviationRequest: deviation request list started", reqID)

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

	totalRecords, deviationRequestsEntity, errResp := h.Options.DeviationRequestService.ListDeviationRequest(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	deviationRequestsListResponse := []coreAPIModel.DeviationRequestResponse{}

	for _, deviationRequestEntity := range deviationRequestsEntity {
		deviationRequestresponse := converter.DeviationRequestEntityToDeviationRequestAPIModelResponse(deviationRequestEntity)
		deviationRequestsListResponse = append(deviationRequestsListResponse, deviationRequestresponse)
	}

	var deviationRequestResponse coreAPIModel.DeviationRequestListResponse
	deviationRequestResponse.TotalRecords = totalRecords
	deviationRequestResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	deviationRequestResponse.DeviationRequest = deviationRequestsListResponse

	log.Info("core>web>deviationRequest: deviation request list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "deviation requests fetched successfully", deviationRequestResponse)
}
