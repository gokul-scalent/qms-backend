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

func (h CoreHandlerRegistry) CreateDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>department: create department started", reqID)

	departmentRequest := &coreAPIModel.Department{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, departmentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	departmentEntity := converter.DepartmentAPIToDepartmentEntity(departmentRequest)

	departmentID, errResp := h.Options.DepartmentService.CreateDepartment(c.Request.Context(), departmentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>department: create department completed & department id is "+strconv.Itoa(departmentID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Department created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>department: partial update department started", reqID)

	departmentIDStr := c.Param("id")
	departmentIDStr = strings.TrimSpace(departmentIDStr)

	if departmentIDStr == "" {
		log.Error("invalid department id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid department id"), nil)
		return
	}

	log.Info("core>web>department: partial department update started for department id "+departmentIDStr, reqID)

	departmentRequest := &coreAPIModel.UpdateDepartmentRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, departmentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	departmentEntity := converter.UpdateDepartmentAPIRequestToDepartmentEntity(departmentRequest)
	departmentEntity.UUID = departmentIDStr

	errResp := h.Options.DepartmentService.PartialUpdateDepartment(c.Request.Context(), departmentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>department: partial update department completed successfully for department id "+departmentIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update department completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>department: delete department started", reqID)

	departmentIDstr := c.Param("id")
	departmentIDstr = strings.TrimSpace(departmentIDstr)

	if departmentIDstr == "" {
		log.Error("invalid department id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Invalid department ID."), nil)
		return
	}

	log.Info("core>web>department: delete department started for department id "+departmentIDstr, reqID)

	errResp := h.Options.DepartmentService.DeleteDepartment(c.Request.Context(), departmentIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>department: delete department completed for department id "+departmentIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "department deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetDepartmentbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>department: get department started", reqID)

	departmentIDstr := c.Param("id")
	departmentIDstr = strings.TrimSpace(departmentIDstr)

	if departmentIDstr == "" {
		log.Error("invalid department id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Invalid department ID."), nil)
		return
	}

	log.Info("core>web>department:get department started for department id "+departmentIDstr, reqID)

	department, errResp := h.Options.DepartmentService.GetDepartmentbyID(c.Request.Context(), departmentIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	departmentResponse := converter.DepartmentEntityToDepartmentAPIModelResponse(department)

	log.Info("core>web>department: department fetched successfully for department id "+departmentIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "department fetched successfully", departmentResponse)
}

func (h CoreHandlerRegistry) ListDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>department: department list started", reqID)

	listFiltersRequest := apimodel.ListFiltersRequest{}

	queryParams := c.Request.URL.Query()

	paramPageValue := queryParams.Get("page")
	pageNo, _ := strconv.Atoi(paramPageValue)

	paramFilterValue := queryParams.Get("filtersJSON")
	var filtersArray []apimodel.Filter
	json.Unmarshal([]byte(paramFilterValue), &filtersArray)

	paramSortOptionValue := queryParams.Get("sortOptionJSON")
	var sortOption apimodel.SortOption
	json.Unmarshal([]byte(paramSortOptionValue), &sortOption)

	listFiltersRequest.Page = pageNo
	listFiltersRequest.Filters = filtersArray
	listFiltersRequest.SortOption = sortOption

	filterEntity := converter.FilterAPIRequestToFilterEntity(listFiltersRequest)

	totalRecords, totalFilteredRecords, departmentsEntity, errResp := h.Options.DepartmentService.ListDepartment(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	departmentsListResponse := []coreAPIModel.DepartmentResponse{}

	for _, departmentEntity := range departmentsEntity {
		departmentResponse := converter.DepartmentEntityToDepartmentAPIModelResponse(departmentEntity)
		departmentsListResponse = append(departmentsListResponse, departmentResponse)
	}

	var departmentResponse coreAPIModel.DepartmentListResponse

	departmentResponse.TotalRecords = totalRecords
	departmentResponse.TotalFilteredRecords = totalFilteredRecords
	departmentResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	departmentResponse.Department = departmentsListResponse

	log.Info("core>web>department: department list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "departments fetched successfully", departmentResponse)
}
