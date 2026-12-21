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
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
)

func (h CoreHandlerRegistry) CreateRoleHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>role: create role started", reqID)

	roleRequest := &coreAPIModel.Role{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, roleRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	roleEntity := converter.RoleAPIToRoleEntity(roleRequest)

	roleID, errResp := h.Options.RolesService.CreateRole(c.Request.Context(), roleEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>role: create role completed & role id is "+strconv.Itoa(roleID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Role created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateRoleHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>role: partial update role started", reqID)

	roleIDStr := c.Param("id")
	roleIDStr = strings.TrimSpace(roleIDStr)

	roleID, err := strconv.Atoi(roleIDStr)
	if err != nil {
		log.Error("invalid role id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid role id"), nil)
		return
	}

	log.Info("core>web>role: partial role update started for role id "+roleIDStr, reqID)

	roleRequest := &coreAPIModel.UpdateRoleRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, roleRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	roleEntity := converter.UpdateRoleAPIRequestToRoleEntity(roleRequest)
	roleEntity.ID = roleID

	errResp := h.Options.RolesService.PartialUpdateRole(c.Request.Context(), roleEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>role: partial update role completed successfully for role id "+roleIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update role completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteRoleHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>role: delete role started", reqID)

	roleIDstr := c.Param("id")
	roleIDstr = strings.TrimSpace(roleIDstr)

	roleID, err := strconv.Atoi(roleIDstr)
	if err != nil {
		log.Error("invalid role id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid role id"), nil)
		return
	}

	log.Info("core>web>role: delete role started for role id "+strconv.Itoa(roleID), reqID)

	errResp := h.Options.RolesService.DeleteRole(c.Request.Context(), roleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>role: delete role completed for role id "+strconv.Itoa(roleID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "role deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetRolebyIDHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>role: get role started", reqID)

	roleIDstr := c.Param("id")
	roleIDstr = strings.TrimSpace(roleIDstr)

	roleID, err := strconv.Atoi(roleIDstr)
	if err != nil {
		log.Error("invalid role id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid role id"), nil)
		return
	}

	log.Info("core>web>role:get role started for role id "+roleIDstr, reqID)

	role, errResp := h.Options.RolesService.GetRolebyID(c.Request.Context(), roleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	roleResponse := converter.RoleEntityToRoleAPIModelResponse(role)

	log.Info("core>web>role: role fetched successfully for role id "+strconv.Itoa(roleID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "role fetched successfully", roleResponse)
}

func (h CoreHandlerRegistry) ListRoleHandler(c *gin.Context) {
	reqID, _ := qmsContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>role: role list started", reqID)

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

	totalRecords, rolesEntity, errResp := h.Options.RolesService.ListRole(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	rolesListResponse := []coreAPIModel.RoleResponse{}

	for _, roleEntity := range rolesEntity {
		roleresponse := converter.RoleEntityToRoleAPIModelResponse(roleEntity)
		rolesListResponse = append(rolesListResponse, roleresponse)
	}

	var roleResponse coreAPIModel.RoleListResponse
	roleResponse.TotalRecords = totalRecords
	roleResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	roleResponse.Role = rolesListResponse

	log.Info("core>web>role: role list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "roles fetched successfully", roleResponse)
}
