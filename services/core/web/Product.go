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

func (h CoreHandlerRegistry) CreateProductHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>product: create product started", reqID)

	productRequest := &coreAPIModel.Product{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, productRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	productEntity := converter.ProductAPIToProductEntity(productRequest)

	productID, errResp := h.Options.ProductService.CreateProduct(c.Request.Context(), productEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>product: create product completed & product id is "+strconv.Itoa(productID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "Product created successfully", nil)
}

func (h CoreHandlerRegistry) PartialUpdateProductHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>product: partial update product started", reqID)

	productIDStr := c.Param("id")
	productIDStr = strings.TrimSpace(productIDStr)

	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		log.Error("invalid product id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid product id"), nil)
		return
	}

	log.Info("core>web>product: partial product update started for product id "+productIDStr, reqID)

	productRequest := &coreAPIModel.UpdateProductRequest{}
	validationErrors, err := validation.DecodeAndValidate(c.Request.Body, productRequest, c)
	if err != nil {
		log.Error(err.Error(), reqID)
		httpUtils.ValidationErrorResponse(c, validationErrors, nil)
		return
	}

	productEntity := converter.UpdateProductAPIRequestToProductEntity(productRequest)
	productEntity.ID = productID

	errResp := h.Options.ProductService.PartialUpdateProduct(c.Request.Context(), productEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>product: partial update product completed successfully for product id "+productIDStr, reqID)
	httpUtils.DataResponse(c, http.StatusOK, "partial update product completed successfully", nil)
}

func (h CoreHandlerRegistry) DeleteProductHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>product: delete product started", reqID)

	productIDstr := c.Param("id")
	productIDstr = strings.TrimSpace(productIDstr)

	productID, err := strconv.Atoi(productIDstr)
	if err != nil {
		log.Error("invalid product id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid product id"), nil)
		return
	}

	log.Info("core>web>product: delete product started for product id "+strconv.Itoa(productID), reqID)

	errResp := h.Options.ProductService.DeleteProduct(c.Request.Context(), productID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	log.Info("core>web>product: delete product completed for product id "+strconv.Itoa(productID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "product deleted successfully", nil)
}

func (h CoreHandlerRegistry) GetProductbyIDHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>product: get product started", reqID)

	productIDstr := c.Param("id")
	productIDstr = strings.TrimSpace(productIDstr)

	productID, err := strconv.Atoi(productIDstr)
	if err != nil {
		log.Error("invalid product id", reqID)
		httpUtils.ErrorResponse(c, errors.ResponseBadRequestError("invalid product id"), nil)
		return
	}

	log.Info("core>web>product:get product started for product id "+productIDstr, reqID)

	product, errResp := h.Options.ProductService.GetProductbyID(c.Request.Context(), productID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	productResponse := converter.ProductEntityToProductAPIModelResponse(product)

	log.Info("core>web>product: product fetched successfully for product id "+strconv.Itoa(productID), reqID)
	httpUtils.DataResponse(c, http.StatusOK, "product fetched successfully", productResponse)
}

func (h CoreHandlerRegistry) ListProductHandler(c *gin.Context) {
	reqID, _ := context.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>product: product list started", reqID)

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

	totalRecords, productsEntity, errResp := h.Options.ProductService.ListProduct(c.Request.Context(), &filterEntity)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		httpUtils.ErrorResponse(c, errResp, nil)
		return
	}

	productsListResponse := []coreAPIModel.ProductResponse{}

	for _, productEntity := range productsEntity {
		productresponse := converter.ProductEntityToProductAPIModelResponse(productEntity)
		productsListResponse = append(productsListResponse, productresponse)
	}

	var productResponse coreAPIModel.ProductListResponse
	productResponse.TotalRecords = totalRecords
	productResponse.NoOfRecordsPerPage = commonConstants.NO_OF_RECORDS_PER_PAGE
	productResponse.Product = productsListResponse

	log.Info("core>web>product: product list completed", reqID)
	httpUtils.DataResponse(c, http.StatusOK, "products fetched successfully", productResponse)
}
