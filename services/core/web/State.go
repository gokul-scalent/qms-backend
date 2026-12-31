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
)

func (h CoreHandlerRegistry) GetStatebyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>state: get state started", reqID)

	stateIDstr := c.Param("id")
	stateIDstr = strings.TrimSpace(stateIDstr)

	stateID, err := strconv.Atoi(stateIDstr)
	if err != nil {
		log.Error("invalid state id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid state id"), nil)
		return
	}

	log.Info("core>web>state:get state started for state id "+stateIDstr, reqID)

	state, errResp := h.Options.StateService.GetStatebyID(c.Request.Context(), stateID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	stateResponse := converter.StateEntityToStateAPIModelResponse(state)

	log.Info("core>web>state: state fetched successfully for state id "+strconv.Itoa(stateID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "state fetched successfully", stateResponse)
}

func (h CoreHandlerRegistry) ListStateHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>state: state list started", reqID)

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

	filteredRecords, statesEntity, errResp := h.Options.StateService.ListState(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	statesListResponse := []coreAPIModel.StateResponse{}

	for _, stateEntity := range statesEntity {
		stateresponse := converter.StateEntityToStateAPIModelResponse(stateEntity)
		statesListResponse = append(statesListResponse, stateresponse)
	}

	var stateResponse coreAPIModel.StateListResponse
	stateResponse.FilteredRecords = filteredRecords
	stateResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	stateResponse.State = statesListResponse

	log.Info("core>web>state: state list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "State list fetched successfully", stateResponse)
}
