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

func (h CoreHandlerRegistry) CreateCftMemberHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cftMember: create cft member started", reqID)

	cftMemberRequest := &coreAPIModel.CftMember{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, cftMemberRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	cftMemberEntity := converter.CftMemberAPIToCftMemberEntity(cftMemberRequest)

	cftMemberID, errResp := h.Options.CftMemberService.CreateCftMember(c.Request.Context(), cftMemberEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cftMember: create cft member completed & cft member id is "+strconv.Itoa(cftMemberID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "CftMember created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateCftMemberHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cftMember: partial update cft member started", reqID)

	cftMemberIDStr := c.Param("id")
	cftMemberIDStr = strings.TrimSpace(cftMemberIDStr)

	if cftMemberIDStr == "" {
		log.Error("invalid cftMember id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cftMember id"), nil)
		return
	}

	log.Info("core>web>cftMember: partial cft member update started for cft member id "+cftMemberIDStr, reqID)

	cftMemberRequest := &coreAPIModel.UpdateCftMemberRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, cftMemberRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	cftMemberEntity := converter.UpdateCftMemberAPIRequestToCftMemberEntity(cftMemberRequest)
	cftMemberEntity.UUID = cftMemberIDStr

	errResp := h.Options.CftMemberService.PartialUpdateCftMember(c.Request.Context(), cftMemberEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cftMember: partial update cft member completed successfully for cft member id "+cftMemberIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update cft member completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteCftMemberHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cftMember: delete cft member started", reqID)

	cftMemberIDstr := c.Param("id")
	cftMemberIDstr = strings.TrimSpace(cftMemberIDstr)

	if cftMemberIDstr == "" {
		log.Error("invalid cftMember id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cftMember id"), nil)
		return
	}

	log.Info("core>web>cftMember: delete cft member started for cft member id "+cftMemberIDstr, reqID)

	errResp := h.Options.CftMemberService.DeleteCftMember(c.Request.Context(), cftMemberIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>cftMember: delete cft member completed for cft member id "+cftMemberIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cft member deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetCftMemberbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cftMember: get cft member started", reqID)

	cftMemberIDstr := c.Param("id")
	cftMemberIDstr = strings.TrimSpace(cftMemberIDstr)

	if cftMemberIDstr == "" {
		log.Error("invalid cftMember id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid cftMember id"), nil)
		return
	}

	log.Info("core>web>cftMember:get cft member started for cft member id "+cftMemberIDstr, reqID)

	cftMember, errResp := h.Options.CftMemberService.GetCftMemberbyID(c.Request.Context(), cftMemberIDstr)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cftMemberResponse := converter.CftMemberEntityToCftMemberAPIModelResponse(cftMember)

	log.Info("core>web>cftMember: cft member fetched successfully for cft member id "+cftMemberIDstr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cft member fetched successfully", cftMemberResponse)
}

func (h CoreHandlerRegistry) ListCftMemberHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>cftMember: cft member list started", reqID)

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

	totalRecords, cftMembersEntity, errResp := h.Options.CftMemberService.ListCftMember(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cftMembersListResponse := []coreAPIModel.CftMemberResponse{}

	for _, cftMemberEntity := range cftMembersEntity {
		cftMemberresponse := converter.CftMemberEntityToCftMemberAPIModelResponse(cftMemberEntity)
		cftMembersListResponse = append(cftMembersListResponse, cftMemberresponse)
	}

	var cftMemberResponse coreAPIModel.CftMemberListResponse
	cftMemberResponse.TotalRecords = totalRecords
	cftMemberResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	cftMemberResponse.CftMember = cftMembersListResponse

	log.Info("core>web>cftMember: cft member list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "cft members fetched successfully", cftMemberResponse)
}
