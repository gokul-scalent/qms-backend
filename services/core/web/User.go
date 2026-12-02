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

func (h CoreHandlerRegistry) CreateUserHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: create user started", reqID)

	userRequest := &coreAPIModel.User{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, userRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	userEntity := converter.UserAPIToUserEntity(userRequest)

	userID, errResp := h.Options.UserService.CreateUser(c.Request.Context(), userEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>user: create user completed & user id is "+strconv.Itoa(userID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "User created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateUserHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: partial update user started", reqID)

	userIDStr := c.Param("id")
	userIDStr = strings.TrimSpace(userIDStr)

	_, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Error("invalid user id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid user id"), nil)
		return
	}

	log.Info("core>web>user: partial user update started for user id "+userIDStr, reqID)

	userRequest := &coreAPIModel.UpdateUserRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, userRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	userEntity := converter.UpdateUserAPIRequestToUserEntity(userRequest)
	userEntity.ID = userIDStr

	errResp := h.Options.UserService.PartialUpdateUser(c.Request.Context(), userEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>user: partial update user completed successfully for user id "+userIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update user completed successfully", nil)
}

func (h CoreHandlerRegistry) GetUserbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: get user started", reqID)

	userIDstr := c.Param("id")
	userIDstr = strings.TrimSpace(userIDstr)

	userID, err := strconv.Atoi(userIDstr)
	if err != nil {
		log.Error("invalid user id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid user id"), nil)
		return
	}

	log.Info("core>web>user:get user started for user id "+userIDstr, reqID)

	user, errResp := h.Options.UserService.GetUserbyID(c.Request.Context(), userID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	userResponse := converter.UserEntityToUserAPIModelResponse(user)

	log.Info("core>web>user: user fetched successfully for user id "+strconv.Itoa(userID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "user fetched successfully", userResponse)
}

func (h CoreHandlerRegistry) ListUserHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: user list started", reqID)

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

	totalRecords, usersEntity, errResp := h.Options.UserService.ListUser(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	usersListResponse := []coreAPIModel.UserResponse{}

	for _, userEntity := range usersEntity {
		userresponse := converter.UserEntityToUserAPIModelResponse(userEntity)
		usersListResponse = append(usersListResponse, userresponse)
	}

	var userResponse coreAPIModel.UserListResponse
	userResponse.TotalRecords = totalRecords
	userResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	userResponse.User = usersListResponse

	log.Info("core>web>user: user list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "users fetched successfully", userResponse)
}
