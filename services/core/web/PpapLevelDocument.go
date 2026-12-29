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

func (h CoreHandlerRegistry) CreatePpapLevelDocumentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: create ppap level document started", reqID)

	ppapLevelDocumentRequest := &coreAPIModel.PpapLevelDocument{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, ppapLevelDocumentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	ppapLevelDocumentEntity := converter.PpapLevelDocumentAPIToPpapLevelDocumentEntity(ppapLevelDocumentRequest)

	ppapLevelDocumentID, errResp := h.Options.PpapLevelDocumentService.CreatePpapLevelDocument(c.Request.Context(), ppapLevelDocumentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: create ppap level document completed & ppap level document id is "+strconv.Itoa(ppapLevelDocumentID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "PpapLevelDocument created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdatePpapLevelDocumentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: partial update ppap level document started", reqID)

	ppapLevelDocumentIDStr := c.Param("id")
	ppapLevelDocumentIDStr = strings.TrimSpace(ppapLevelDocumentIDStr)

	ppapLevelDocumentID, err := strconv.Atoi(ppapLevelDocumentIDStr)
	if err != nil {
		log.Error("invalid ppapLevelDocument id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapLevelDocument id"), nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: partial ppap level document update started for ppap level document id "+ppapLevelDocumentIDStr, reqID)

	ppapLevelDocumentRequest := &coreAPIModel.UpdatePpapLevelDocumentRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, ppapLevelDocumentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	ppapLevelDocumentEntity := converter.UpdatePpapLevelDocumentAPIRequestToPpapLevelDocumentEntity(ppapLevelDocumentRequest)
	ppapLevelDocumentEntity.ID = ppapLevelDocumentID

	errResp := h.Options.PpapLevelDocumentService.PartialUpdatePpapLevelDocument(c.Request.Context(), ppapLevelDocumentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: partial update ppap level document completed successfully for ppap level document id "+ppapLevelDocumentIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update ppap level document completed successfully", nil)
}

func (h CoreHandlerRegistry) UpdatePpapLevelDocumentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: update ppap level document started ", reqID)

	ppapLevelDocumentIDStr := c.Param("id")
	ppapLevelDocumentIDStr = strings.TrimSpace(ppapLevelDocumentIDStr)

	ppapLevelDocumentID, err := strconv.Atoi(ppapLevelDocumentIDStr)
	if err != nil {
		log.Error("invalid ppapLevelDocument id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapLevelDocument id"), nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: ppap level document update started for ppap level document id "+ppapLevelDocumentIDStr, reqID)

	ppapLevelDocumentRequest := &coreAPIModel.PpapLevelDocument{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, ppapLevelDocumentRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	ppapLevelDocumentEntity := converter.PpapLevelDocumentAPIToPpapLevelDocumentEntity(ppapLevelDocumentRequest)
	ppapLevelDocumentEntity.ID = ppapLevelDocumentID

	errResp := h.Options.PpapLevelDocumentService.UpdatePpapLevelDocument(c.Request.Context(), ppapLevelDocumentEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: update ppap level document completed successfully for ppap level document id "+ppapLevelDocumentIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "web: update ppap level document completed successfully", nil)
}

func (h CoreHandlerRegistry) DeletePpapLevelDocumentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: delete ppap level document started", reqID)

	ppapLevelDocumentIDstr := c.Param("id")
	ppapLevelDocumentIDstr = strings.TrimSpace(ppapLevelDocumentIDstr)

	ppapLevelDocumentID, err := strconv.Atoi(ppapLevelDocumentIDstr)
	if err != nil {
		log.Error("invalid ppapLevelDocument id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapLevelDocument id"), nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: delete ppap level document started for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)

	errResp := h.Options.PpapLevelDocumentService.DeletePpapLevelDocument(c.Request.Context(), ppapLevelDocumentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>ppapLevelDocument: delete ppap level document completed for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap level document deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetPpapLevelDocumentbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: get ppap level document started", reqID)

	ppapLevelDocumentIDstr := c.Param("id")
	ppapLevelDocumentIDstr = strings.TrimSpace(ppapLevelDocumentIDstr)

	ppapLevelDocumentID, err := strconv.Atoi(ppapLevelDocumentIDstr)
	if err != nil {
		log.Error("invalid ppapLevelDocument id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid ppapLevelDocument id"), nil)
		return
	}

	log.Info("core>web>ppapLevelDocument:get ppap level document started for ppap level document id "+ppapLevelDocumentIDstr, reqID)

	ppapLevelDocument, errResp := h.Options.PpapLevelDocumentService.GetPpapLevelDocumentbyID(c.Request.Context(), ppapLevelDocumentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	ppapLevelDocumentResponse := converter.PpapLevelDocumentEntityToPpapLevelDocumentAPIModelResponse(ppapLevelDocument)

	log.Info("core>web>ppapLevelDocument: ppap level document fetched successfully for ppap level document id "+strconv.Itoa(ppapLevelDocumentID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap level document fetched successfully", ppapLevelDocumentResponse)
}

func (h CoreHandlerRegistry) ListPpapLevelDocumentHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>ppapLevelDocument: ppap level document list started", reqID)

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

	totalRecords, ppapLevelDocumentsEntity, errResp := h.Options.PpapLevelDocumentService.ListPpapLevelDocument(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	ppapLevelDocumentsListResponse := []coreAPIModel.PpapLevelDocumentResponse{}

	for _, ppapLevelDocumentEntity := range ppapLevelDocumentsEntity {
		ppapLevelDocumentresponse := converter.PpapLevelDocumentEntityToPpapLevelDocumentAPIModelResponse(ppapLevelDocumentEntity)
		ppapLevelDocumentsListResponse = append(ppapLevelDocumentsListResponse, ppapLevelDocumentresponse)
	}

	var ppapLevelDocumentResponse coreAPIModel.PpapLevelDocumentListResponse
	ppapLevelDocumentResponse.TotalRecords = totalRecords
	ppapLevelDocumentResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	ppapLevelDocumentResponse.PpapLevelDocument = ppapLevelDocumentsListResponse

	log.Info("core>web>ppapLevelDocument: ppap level document list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "ppap level documents fetched successfully", ppapLevelDocumentResponse)
}
