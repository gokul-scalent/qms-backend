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

func (h CoreHandlerRegistry) CreateBusinessUnitDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: create business unit department started", reqID)

	businessUnitDepartmentRequest := &coreAPIModel.BusinessUnitDepartment{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, businessUnitDepartmentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	businessUnitDepartmentEntity := converter.BusinessUnitDepartmentAPIToBusinessUnitDepartmentEntity(businessUnitDepartmentRequest)

	businessUnitDepartmentID, errResp := h.Options.BusinessUnitDepartmentService.CreateBusinessUnitDepartment(c.Request.Context(), businessUnitDepartmentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>businessUnitDepartment: create business unit department completed & business unit department id is "+strconv.Itoa(businessUnitDepartmentID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "BusinessUnitDepartment created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateBusinessUnitDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: partial update started", reqID)

	budUUID := strings.TrimSpace(c.Param("id"))
	if budUUID == "" {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid business unit department id"), nil)
		return
	}

	req := &coreAPIModel.UpdateBusinessUnitDepartmentRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	bud := converter.UpdateBusinessUnitDepartmentAPIRequestToBusinessUnitDepartmentEntity(req)
	bud.UUID = budUUID

	if errResp := h.Options.BusinessUnitDepartmentService.PartialUpdateBusinessUnitDepartment(c.Request.Context(), bud); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	httpUtils.DataResponse(c, http.StatusOK, "business unit department updated successfully", nil)
}

func (h CoreHandlerRegistry) UpdateBusinessUnitDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: update started", reqID)

	budUUID := strings.TrimSpace(c.Param("id"))
	if budUUID == "" {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid business unit department id"), nil)
		return
	}

	req := &coreAPIModel.BusinessUnitDepartment{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, req, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	bud := converter.BusinessUnitDepartmentAPIToBusinessUnitDepartmentEntity(req)
	bud.UUID = budUUID

	if errResp := h.Options.BusinessUnitDepartmentService.UpdateBusinessUnitDepartment(c.Request.Context(), bud); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	httpUtils.DataResponse(c, http.StatusOK, "business unit department updated successfully", nil)
}

func (h CoreHandlerRegistry) DeleteBusinessUnitDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: delete started", reqID)

	budUUID := strings.TrimSpace(c.Param("id"))
	if budUUID == "" {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid business unit department id"), nil)
		return
	}

	if errResp := h.Options.BusinessUnitDepartmentService.DeleteBusinessUnitDepartment(c.Request.Context(), budUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	httpUtils.DataResponse(c, http.StatusOK, "business unit department deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetBusinessUnitDepartmentbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: get started", reqID)

	budUUID := strings.TrimSpace(c.Param("id"))
	if budUUID == "" {
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid business unit department id"), nil)
		return
	}

	bud, errResp := h.Options.BusinessUnitDepartmentService.GetBusinessUnitDepartmentbyID(c.Request.Context(), budUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	httpUtils.DataResponse(c, http.StatusOK, "business unit department fetched successfully",
		converter.BusinessUnitDepartmentEntityToBusinessUnitDepartmentAPIModelResponse(bud))
}

func (h CoreHandlerRegistry) ListBusinessUnitDepartmentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>businessUnitDepartment: list started", reqID)

	queryParams := c.Request.URL.Query()
	pageNo, _ := strconv.Atoi(queryParams.Get("page"))

	var filtersArray []apimodel.Filter
	json.Unmarshal([]byte(queryParams.Get("filtersJSON")), &filtersArray)

	var sortOption apimodel.SortOption
	json.Unmarshal([]byte(queryParams.Get("sortOptionJSON")), &sortOption)

	filterEntity := converter.FilterAPIRequestToFilterEntity(apimodel.ListFiltersRequest{
		Page:       pageNo,
		Filters:    filtersArray,
		SortOption: sortOption,
	})

	total, filtered, list, errResp := h.Options.BusinessUnitDepartmentService.ListBusinessUnitDepartment(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	items := make([]coreAPIModel.BusinessUnitDepartmentResponse, 0, len(list))
	for _, bud := range list {
		items = append(items, converter.BusinessUnitDepartmentEntityToBusinessUnitDepartmentAPIModelResponse(bud))
	}

	httpUtils.DataResponse(c, http.StatusOK, "business unit departments fetched successfully", coreAPIModel.BusinessUnitDepartmentListResponse{
		TotalRecords:           total,
		TotalFilteredRecords:   filtered,
		NoOfRecordsPerPage:     commonConstants.NO_OF_RECORDS_PER_PAGE,
		BusinessUnitDepartment: items,
	})
}
