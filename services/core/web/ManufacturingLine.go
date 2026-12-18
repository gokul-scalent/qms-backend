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

func (h CoreHandlerRegistry) CreateManufacturingLineHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>manufacturingLine: create manufacturing line started", reqID)

	manufacturingLineRequest := &coreAPIModel.ManufacturingLine{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, manufacturingLineRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	manufacturingLineEntity := converter.ManufacturingLineAPIToManufacturingLineEntity(manufacturingLineRequest)

	manufacturingLineID, errResp := h.Options.ManufacturingLineService.CreateManufacturingLine(c.Request.Context(), manufacturingLineEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>manufacturingLine: create manufacturing line completed & manufacturing line id is "+strconv.Itoa(manufacturingLineID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ManufacturingLine created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateManufacturingLineHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>manufacturingLine: partial update manufacturing line started", reqID)

	manufacturingLineIDStr := c.Param("id")
	manufacturingLineIDStr = strings.TrimSpace(manufacturingLineIDStr)

	manufacturingLineID, err := strconv.Atoi(manufacturingLineIDStr)
	if err != nil {
		log.Error("invalid manufacturingLine id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid manufacturingLine id"), nil)
		return
	}

	log.Info("core>web>manufacturingLine: partial manufacturing line update started for manufacturing line id "+manufacturingLineIDStr, reqID)

	manufacturingLineRequest := &coreAPIModel.UpdateManufacturingLineRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, manufacturingLineRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	manufacturingLineEntity := converter.UpdateManufacturingLineAPIRequestToManufacturingLineEntity(manufacturingLineRequest)
	manufacturingLineEntity.ID = manufacturingLineID

	errResp := h.Options.ManufacturingLineService.PartialUpdateManufacturingLine(c.Request.Context(), manufacturingLineEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>manufacturingLine: partial update manufacturing line completed successfully for manufacturing line id "+manufacturingLineIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update manufacturing line completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteManufacturingLineHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>manufacturingLine: delete manufacturing line started", reqID)

	manufacturingLineIDstr := c.Param("id")
	manufacturingLineIDstr = strings.TrimSpace(manufacturingLineIDstr)

	manufacturingLineID, err := strconv.Atoi(manufacturingLineIDstr)
	if err != nil {
		log.Error("invalid manufacturingLine id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid manufacturingLine id"), nil)
		return
	}

	log.Info("core>web>manufacturingLine: delete manufacturing line started for manufacturing line id "+strconv.Itoa(manufacturingLineID), reqID)

	errResp := h.Options.ManufacturingLineService.DeleteManufacturingLine(c.Request.Context(), manufacturingLineID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>manufacturingLine: delete manufacturing line completed for manufacturing line id "+strconv.Itoa(manufacturingLineID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "manufacturing line deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetManufacturingLinebyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>manufacturingLine: get manufacturing line started", reqID)

	manufacturingLineIDstr := c.Param("id")
	manufacturingLineIDstr = strings.TrimSpace(manufacturingLineIDstr)

	manufacturingLineID, err := strconv.Atoi(manufacturingLineIDstr)
	if err != nil {
		log.Error("invalid manufacturingLine id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid manufacturingLine id"), nil)
		return
	}

	log.Info("core>web>manufacturingLine:get manufacturing line started for manufacturing line id "+manufacturingLineIDstr, reqID)

	manufacturingLine, errResp := h.Options.ManufacturingLineService.GetManufacturingLinebyID(c.Request.Context(), manufacturingLineID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	manufacturingLineResponse := converter.ManufacturingLineEntityToManufacturingLineAPIModelResponse(manufacturingLine)

	log.Info("core>web>manufacturingLine: manufacturing line fetched successfully for manufacturing line id "+strconv.Itoa(manufacturingLineID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "manufacturing line fetched successfully", manufacturingLineResponse)
}

func (h CoreHandlerRegistry) ListManufacturingLineHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>manufacturingLine: manufacturing line list started", reqID)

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

	totalRecords, manufacturingLinesEntity, errResp := h.Options.ManufacturingLineService.ListManufacturingLine(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	manufacturingLinesListResponse := []coreAPIModel.ManufacturingLineResponse{}

	for _, manufacturingLineEntity := range manufacturingLinesEntity {
		manufacturingLineresponse := converter.ManufacturingLineEntityToManufacturingLineAPIModelResponse(manufacturingLineEntity)
		manufacturingLinesListResponse = append(manufacturingLinesListResponse, manufacturingLineresponse)
	}

	var manufacturingLineResponse coreAPIModel.ManufacturingLineListResponse
	manufacturingLineResponse.TotalRecords = totalRecords
	manufacturingLineResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	manufacturingLineResponse.ManufacturingLine = manufacturingLinesListResponse

	log.Info("core>web>manufacturingLine: manufacturing line list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "manufacturing lines fetched successfully", manufacturingLineResponse)
}
