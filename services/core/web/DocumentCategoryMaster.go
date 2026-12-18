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

func (h CoreHandlerRegistry) CreateDocumentCategoryMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>documentCategoryMaster: create document category master started", reqID)

	documentCategoryMasterRequest := &coreAPIModel.DocumentCategoryMaster{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, documentCategoryMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	documentCategoryMasterEntity := converter.DocumentCategoryMasterAPIToDocumentCategoryMasterEntity(documentCategoryMasterRequest)

	documentCategoryMasterID, errResp := h.Options.DocumentCategoryMasterService.CreateDocumentCategoryMaster(c.Request.Context(), documentCategoryMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>documentCategoryMaster: create document category master completed & document category master id is "+strconv.Itoa(documentCategoryMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "DocumentCategoryMaster created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateDocumentCategoryMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>documentCategoryMaster: partial update document category master started", reqID)

	documentCategoryMasterIDStr := c.Param("id")
	documentCategoryMasterIDStr = strings.TrimSpace(documentCategoryMasterIDStr)

	documentCategoryMasterID, err := strconv.Atoi(documentCategoryMasterIDStr)
	if err != nil {
		log.Error("invalid documentCategoryMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid documentCategoryMaster id"), nil)
		return
	}

	log.Info("core>web>documentCategoryMaster: partial document category master update started for document category master id "+documentCategoryMasterIDStr, reqID)

	documentCategoryMasterRequest := &coreAPIModel.UpdateDocumentCategoryMasterRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, documentCategoryMasterRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	documentCategoryMasterEntity := converter.UpdateDocumentCategoryMasterAPIRequestToDocumentCategoryMasterEntity(documentCategoryMasterRequest)
	documentCategoryMasterEntity.ID = documentCategoryMasterID

	errResp := h.Options.DocumentCategoryMasterService.PartialUpdateDocumentCategoryMaster(c.Request.Context(), documentCategoryMasterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>documentCategoryMaster: partial update document category master completed successfully for document category master id "+documentCategoryMasterIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update document category master completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteDocumentCategoryMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>documentCategoryMaster: delete document category master started", reqID)

	documentCategoryMasterIDstr := c.Param("id")
	documentCategoryMasterIDstr = strings.TrimSpace(documentCategoryMasterIDstr)

	documentCategoryMasterID, err := strconv.Atoi(documentCategoryMasterIDstr)
	if err != nil {
		log.Error("invalid documentCategoryMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid documentCategoryMaster id"), nil)
		return
	}

	log.Info("core>web>documentCategoryMaster: delete document category master started for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)

	errResp := h.Options.DocumentCategoryMasterService.DeleteDocumentCategoryMaster(c.Request.Context(), documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>documentCategoryMaster: delete document category master completed for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "document category master deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetDocumentCategoryMasterbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>documentCategoryMaster: get document category master started", reqID)

	documentCategoryMasterIDstr := c.Param("id")
	documentCategoryMasterIDstr = strings.TrimSpace(documentCategoryMasterIDstr)

	documentCategoryMasterID, err := strconv.Atoi(documentCategoryMasterIDstr)
	if err != nil {
		log.Error("invalid documentCategoryMaster id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid documentCategoryMaster id"), nil)
		return
	}

	log.Info("core>web>documentCategoryMaster:get document category master started for document category master id "+documentCategoryMasterIDstr, reqID)

	documentCategoryMaster, errResp := h.Options.DocumentCategoryMasterService.GetDocumentCategoryMasterbyID(c.Request.Context(), documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	documentCategoryMasterResponse := converter.DocumentCategoryMasterEntityToDocumentCategoryMasterAPIModelResponse(documentCategoryMaster)

	log.Info("core>web>documentCategoryMaster: document category master fetched successfully for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "document category master fetched successfully", documentCategoryMasterResponse)
}

func (h CoreHandlerRegistry) ListDocumentCategoryMasterHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>documentCategoryMaster: document category master list started", reqID)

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

	totalRecords, documentCategoryMastersEntity, errResp := h.Options.DocumentCategoryMasterService.ListDocumentCategoryMaster(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	documentCategoryMastersListResponse := []coreAPIModel.DocumentCategoryMasterResponse{}

	for _, documentCategoryMasterEntity := range documentCategoryMastersEntity {
		documentCategoryMasterresponse := converter.DocumentCategoryMasterEntityToDocumentCategoryMasterAPIModelResponse(documentCategoryMasterEntity)
		documentCategoryMastersListResponse = append(documentCategoryMastersListResponse, documentCategoryMasterresponse)
	}

	var documentCategoryMasterResponse coreAPIModel.DocumentCategoryMasterListResponse
	documentCategoryMasterResponse.TotalRecords = totalRecords
	documentCategoryMasterResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	documentCategoryMasterResponse.DocumentCategoryMaster = documentCategoryMastersListResponse

	log.Info("core>web>documentCategoryMaster: document category master list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "document category masters fetched successfully", documentCategoryMasterResponse)
}
