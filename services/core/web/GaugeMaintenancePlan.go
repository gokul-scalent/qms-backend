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

func (h CoreHandlerRegistry) CreateGaugeMaintenancePlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: create gauge maintenance plan started", reqID)

	gaugeMaintenancePlanRequest := &coreAPIModel.GaugeMaintenancePlan{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMaintenancePlanRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMaintenancePlanEntity := converter.GaugeMaintenancePlanAPIToGaugeMaintenancePlanEntity([]coreAPIModel.GaugeMaintenancePlan{*gaugeMaintenancePlanRequest})

	gaugeMaintenancePlanID, errResp := h.Options.GaugeMaintenancePlanService.CreateGaugeMaintenancePlan(c.Request.Context(), gaugeMaintenancePlanEntity[0])
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: create gauge maintenance plan completed & gauge maintenance plan id is "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "GaugeMaintenancePlan created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateGaugeMaintenancePlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: partial update gauge maintenance plan started", reqID)

	gaugeMaintenancePlanIDStr := c.Param("id")
	gaugeMaintenancePlanIDStr = strings.TrimSpace(gaugeMaintenancePlanIDStr)

	gaugeMaintenancePlanID, err := strconv.Atoi(gaugeMaintenancePlanIDStr)
	if err != nil {
		log.Error("invalid gaugeMaintenancePlan id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaintenancePlan id"), nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: partial gauge maintenance plan update started for gauge maintenance plan id "+gaugeMaintenancePlanIDStr, reqID)

	gaugeMaintenancePlanRequest := &coreAPIModel.UpdateGaugeMaintenancePlanRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMaintenancePlanRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMaintenancePlanEntity := converter.UpdateGaugeMaintenancePlanAPIRequestToGaugeMaintenancePlanEntity(gaugeMaintenancePlanRequest)
	gaugeMaintenancePlanEntity.ID = gaugeMaintenancePlanID

	errResp := h.Options.GaugeMaintenancePlanService.PartialUpdateGaugeMaintenancePlan(c.Request.Context(), gaugeMaintenancePlanEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: partial update gauge maintenance plan completed successfully for gauge maintenance plan id "+gaugeMaintenancePlanIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update gauge maintenance plan completed successfully", nil)
}

func (h CoreHandlerRegistry) UpdateGaugeMaintenancePlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: update gauge maintenance plan started ", reqID)

	gaugeMaintenancePlanIDStr := c.Param("id")
	gaugeMaintenancePlanIDStr = strings.TrimSpace(gaugeMaintenancePlanIDStr)

	gaugeMaintenancePlanID, err := strconv.Atoi(gaugeMaintenancePlanIDStr)
	if err != nil {
		log.Error("invalid gaugeMaintenancePlan id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaintenancePlan id"), nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: gauge maintenance plan update started for gauge maintenance plan id "+gaugeMaintenancePlanIDStr, reqID)

	gaugeMaintenancePlanRequest := &coreAPIModel.GaugeMaintenancePlan{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, gaugeMaintenancePlanRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	gaugeMaintenancePlanEntity := converter.GaugeMaintenancePlanAPIToGaugeMaintenancePlanEntity([]coreAPIModel.GaugeMaintenancePlan{*gaugeMaintenancePlanRequest})
	gaugeMaintenancePlanEntity[0].ID = gaugeMaintenancePlanID

	errResp := h.Options.GaugeMaintenancePlanService.UpdateGaugeMaintenancePlan(c.Request.Context(), gaugeMaintenancePlanEntity[0])
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: update gauge maintenance plan completed successfully for gauge maintenance plan id "+gaugeMaintenancePlanIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "web: update gauge maintenance plan completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteGaugeMaintenancePlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: delete gauge maintenance plan started", reqID)

	gaugeMaintenancePlanIDstr := c.Param("id")
	gaugeMaintenancePlanIDstr = strings.TrimSpace(gaugeMaintenancePlanIDstr)

	gaugeMaintenancePlanID, err := strconv.Atoi(gaugeMaintenancePlanIDstr)
	if err != nil {
		log.Error("invalid gaugeMaintenancePlan id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaintenancePlan id"), nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: delete gauge maintenance plan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)

	errResp := h.Options.GaugeMaintenancePlanService.DeleteGaugeMaintenancePlan(c.Request.Context(), gaugeMaintenancePlanID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan: delete gauge maintenance plan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge maintenance plan deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetGaugeMaintenancePlanbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: get gauge maintenance plan started", reqID)

	gaugeMaintenancePlanIDstr := c.Param("id")
	gaugeMaintenancePlanIDstr = strings.TrimSpace(gaugeMaintenancePlanIDstr)

	gaugeMaintenancePlanID, err := strconv.Atoi(gaugeMaintenancePlanIDstr)
	if err != nil {
		log.Error("invalid gaugeMaintenancePlan id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid gaugeMaintenancePlan id"), nil)
		return
	}

	log.Info("core>web>gaugeMaintenancePlan:get gauge maintenance plan started for gauge maintenance plan id "+gaugeMaintenancePlanIDstr, reqID)

	gaugeMaintenancePlan, errResp := h.Options.GaugeMaintenancePlanService.GetGaugeMaintenancePlanbyID(c.Request.Context(), gaugeMaintenancePlanID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	gaugeMaintenancePlanResponse := converter.GaugeMaintenancePlanEntityToGaugeMaintenancePlanAPIModelResponse(gaugeMaintenancePlan)

	log.Info("core>web>gaugeMaintenancePlan: gauge maintenance plan fetched successfully for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge maintenance plan fetched successfully", gaugeMaintenancePlanResponse)
}

func (h CoreHandlerRegistry) ListGaugeMaintenancePlanHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>gaugeMaintenancePlan: gauge maintenance plan list started", reqID)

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

	totalRecords, gaugeMaintenancePlansEntity, errResp := h.Options.GaugeMaintenancePlanService.ListGaugeMaintenancePlan(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	gaugeMaintenancePlansListResponse := []coreAPIModel.GaugeMaintenancePlanResponse{}

	for _, gaugeMaintenancePlanEntity := range gaugeMaintenancePlansEntity {
		gaugeMaintenancePlanresponse := converter.GaugeMaintenancePlanEntityToGaugeMaintenancePlanAPIModelResponse(gaugeMaintenancePlanEntity)
		gaugeMaintenancePlansListResponse = append(gaugeMaintenancePlansListResponse, gaugeMaintenancePlanresponse)
	}

	var gaugeMaintenancePlanResponse coreAPIModel.GaugeMaintenancePlanListResponse
	gaugeMaintenancePlanResponse.TotalRecords = totalRecords
	gaugeMaintenancePlanResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	gaugeMaintenancePlanResponse.GaugeMaintenancePlan = gaugeMaintenancePlansListResponse

	log.Info("core>web>gaugeMaintenancePlan: gauge maintenance plan list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "gauge maintenance plans fetched successfully", gaugeMaintenancePlanResponse)
}
