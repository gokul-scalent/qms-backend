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

func (h CoreHandlerRegistry) GetCitybyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>city: get city started", reqID)

	cityIDstr := c.Param("id")
	cityIDstr = strings.TrimSpace(cityIDstr)

	cityID, err := strconv.Atoi(cityIDstr)
	if err != nil {
		log.Error("invalid city id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid city id"), nil)
		return
	}

	log.Info("core>web>city:get city started for city id "+cityIDstr, reqID)

	city, errResp := h.Options.CityService.GetCitybyID(c.Request.Context(), cityID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	cityResponse := converter.CityEntityToCityAPIModelResponse(city)

	log.Info("core>web>city: city fetched successfully for city id "+strconv.Itoa(cityID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "city fetched successfully", cityResponse)
}

func (h CoreHandlerRegistry) ListCityHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>city: city list started", reqID)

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

	filteredRecords, citysEntity, errResp := h.Options.CityService.ListCity(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	citysListResponse := []coreAPIModel.CityResponse{}

	for _, cityEntity := range citysEntity {
		cityresponse := converter.CityEntityToCityAPIModelResponse(cityEntity)
		citysListResponse = append(citysListResponse, cityresponse)
	}

	var cityResponse coreAPIModel.CityListResponse
	cityResponse.FilteredRecords = filteredRecords
	cityResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	cityResponse.City = citysListResponse

	log.Info("core>web>city: city list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "City list fetched successfully", cityResponse)
}

func (h CoreHandlerRegistry) CreateCityHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>city: create city started", reqID)

	cityRequest := &coreAPIModel.City{}
	err := c.BindJSON(&cityRequest)
	if err != nil {
		log.Error("core>web>city: invalid request body", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid request body"), nil)
		return
	}

	cityEntity := converter.CityAPIToCityEntity(cityRequest)

	cityID, errResp := h.Options.CityService.CreateCity(c.Request.Context(), &cityEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>city: create city completed id is "+strconv.Itoa(cityID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "City created successfully", nil)
}
