package web

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/mail"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/scalent.io/qms-backend/apimodel"
	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	httpUtils "github.com/scalent.io/qms-backend/pkg/utils"
	"github.com/scalent.io/qms-backend/pkg/validation"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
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

	userID, err := strconv.Atoi(userIDStr)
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
	userEntity.ID = userID

	errResp := h.Options.UserService.PartialUpdateUser(c.Request.Context(), userEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>user: partial update user completed successfully for user id "+userIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update user completed successfully", nil)
}

func (h CoreHandlerRegistry) UpdateUserHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: update user started ", reqID)

	userIDStr := c.Param("id")
	userIDStr = strings.TrimSpace(userIDStr)

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Error("invalid user id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid user id"), nil)
		return
	}

	log.Info("core>web>user: user update started for user id "+userIDStr, reqID)

	userRequest := &coreAPIModel.User{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, userRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	userEntity := converter.UserAPIToUserEntity(userRequest)
	userEntity.ID = userID

	errResp := h.Options.UserService.UpdateUser(c.Request.Context(), userEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>user: update user completed successfully for user id "+userIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "web: update user completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteUserHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: delete user started", reqID)

	userIDstr := c.Param("id")
	userIDstr = strings.TrimSpace(userIDstr)

	userID, err := strconv.Atoi(userIDstr)
	if err != nil {
		log.Error("invalid user id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid user id"), nil)
		return
	}

	log.Info("core>web>user: delete user started for user id "+strconv.Itoa(userID), reqID)

	errResp := h.Options.UserService.DeleteUser(c.Request.Context(), userID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>user: delete user completed for user id "+strconv.Itoa(userID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "user deleted successfully", nil)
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

	totalRecords, totalFilteredRecords, usersEntity, errResp := h.Options.UserService.ListUser(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	usersListResponse := []coreAPIModel.UserResponse{}

	for _, userEntity := range usersEntity {
		userResponse := converter.UserEntityToUserAPIModelResponse(userEntity)
		usersListResponse = append(usersListResponse, userResponse)
	}

	var userResponse coreAPIModel.UserListResponse
	userResponse.TotalRecords = totalRecords
	userResponse.TotalFilteredRecords = totalFilteredRecords
	userResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	userResponse.User = usersListResponse

	log.Info("core>web>user: user list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Users list fetched successfully", userResponse)
}

func (h CoreHandlerRegistry) ImportUsersHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>user: import users started", reqID)

	const MULTIPART_FORM_MAX_MEMORY_SIZE = 5242880 // 5 MB

	err := c.Request.ParseMultipartForm(MULTIPART_FORM_MAX_MEMORY_SIZE)
	if err != nil {
		log.Error("error while parsing form data: "+err.Error(), reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("error while parsing form data"), nil)
		return
	}

	form := c.Request.MultipartForm
	if form != nil {
		defer form.RemoveAll()
	}

	files := form.File["file"]

	if len(files) == 0 {
		log.Error("csv file is required", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("CSV file is required"), nil)
		return
	} else if len(files) > 1 {
		log.Error("only 1 csv file is allowed", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Only 1 CSV file is allowed to upload"), nil)
		return
	}

	filename := filepath.Base(files[0].Filename)
	ext := strings.ToLower(filepath.Ext(filename))

	if ext != ".csv" {
		log.Error("not a csv file", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Not a csv file"), nil)
		return
	}

	file, err := files[0].Open()
	if err != nil {
		log.Error("failed to open file: "+err.Error(), reqID)
		httpUtils.ErrorResponse(c, errors.ResponseInternalServerError("Failed to open file"), nil)
		return
	}
	defer file.Close()

	utf8Reader := transform.NewReader(file, charmap.Windows1252.NewDecoder())

	reader := csv.NewReader(utf8Reader)
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		log.Error("failed to read csv: "+err.Error(), reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Some error occurred while opening the CSV file"), nil)
		return
	}

	if len(records) <= 1 {
		log.Error("csv file is empty or only contains header", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("CSV file is empty"), nil)
		return
	}

	// Expected columns:
	// first_name, last_name, email, mobile, plant_roles

	requiredCols := 5

	// Validate header column count, same as LHB.
	if len(records[0]) < requiredCols {
		log.Error("csv is missing columns", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("CSV is missing required columns. Expected First Name, Last Name, Email, Mobile, Plant Roles."), nil)
		return
	}

	var users []entity.User
	seenEmails := make(map[string]int)

	for i := 1; i < len(records); i++ {
		record := records[i]
		rowNum := i + 1

		// Ignore completely empty rows.
		emptyRow := true
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				emptyRow = false
				break
			}
		}

		if emptyRow {
			continue
		}

		// Strict validation for column count.
		if len(record) < requiredCols {
			log.Error("csv row "+strconv.Itoa(rowNum)+" has fewer columns: "+strconv.Itoa(len(record)), reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+" has fewer columns than expected."), nil)
			return
		}

		if len(record) > requiredCols {
			log.Error("csv row "+strconv.Itoa(rowNum)+" has extra columns: "+strconv.Itoa(len(record)), reqID)
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+" has extra columns. Only 5 fields are allowed."), nil)
			return
		}

		// Read columns using indexes, same as LHB.
		firstName := strings.TrimSpace(record[0])
		lastName := strings.TrimSpace(record[1])
		email := strings.ToLower(strings.TrimSpace(record[2]))
		mobile := strings.TrimSpace(record[3])
		plantRoles := strings.TrimSpace(record[4])

		if firstName == "" {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": First name is required"), nil)
			return
		}

		if email == "" {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Email is required"), nil)
			return
		}

		parsedEmail, err := mail.ParseAddress(email)
		if err != nil || parsedEmail.Address != email {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Invalid email address"), nil)
			return
		}

		if previousRow, exists := seenEmails[email]; exists {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Email '"+email+"' already exists in CSV row "+strconv.Itoa(previousRow)), nil)
			return
		}

		seenEmails[email] = rowNum

		if plantRoles == "" {
			httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Plant and role assignment is required"), nil)
			return
		}

		user := entity.User{
			FirstName:     firstName,
			LastName:      lastName,
			Email:         email,
			Mobile:        mobile,
			Status:        "ACTIVE",
			IsPasswordSet: "NO",
			PlantRoles:    make([]entity.PlantRoleAssignment, 0),
		}

		// Multiple assignments are separated by semicolon.
		assignments := strings.Split(plantRoles, ";")
		seenAssignments := make(map[string]bool)

		for _, assignment := range assignments {
			assignment = strings.TrimSpace(assignment)

			// Expected format: PLANT_NSK - PLANT_ADMIN
			parts := strings.SplitN(assignment, "-", 2)

			if len(parts) != 2 {
				httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Invalid plant-role format '"+assignment+"'. Expected PLANT_CODE - ROLE_CODE"), nil)
				return
			}

			plantCode := strings.ToUpper(strings.TrimSpace(parts[0]))
			roleCode := strings.ToUpper(strings.TrimSpace(parts[1]))

			if plantCode == "" || roleCode == "" {
				httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Plant code and role code are required"), nil)
				return
			}

			key := plantCode + "|" + roleCode

			if seenAssignments[key] {
				httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("Row "+strconv.Itoa(rowNum)+": Duplicate assignment '"+assignment+"'"), nil)
				return
			}

			seenAssignments[key] = true

			user.PlantRoles = append(user.PlantRoles, entity.PlantRoleAssignment{
				PlantCode: plantCode,
				RoleCode:  roleCode,
			},
			)
		}

		users = append(users, user)
	}

	if len(users) == 0 {
		log.Error("no valid users found in csv", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("No valid users found in CSV"), nil)
		return
	}

	successCount, errResp := h.Options.UserService.ImportUsers(c.Request.Context(), users)

	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	response := coreAPIModel.ImportUsersResponse{
		SuccessCount: successCount,
		FailureCount: 0,
	}

	log.Info("core>web>user: import users completed. Success: "+strconv.Itoa(successCount), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Users imported successfully", response)
}
