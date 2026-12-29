package service

import (
	"context"
	"strconv"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type ProductServiceImpl struct {
	productRepo     ProductRepo
	commonFunctions CommonFunctionRepo
}

func NewProductServiceImpl(productRepo ProductRepo, commonFunctions CommonFunctionRepo) (*ProductServiceImpl, error) {
	return &ProductServiceImpl{
		productRepo:     productRepo,
		commonFunctions: commonFunctions,
	}, nil
}

func (s *ProductServiceImpl) CreateProduct(ctx context.Context, product entity.Product) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>product: create product started", reqID)

	productUUID, err := s.commonFunctions.GenerateUUID(ctx, "manufacturing_lines")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add product. Please try again later.")
	}

	product.UUID = productUUID

	productID, errResp := s.productRepo.CreateProduct(ctx, product)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>product: create product completed & product id is "+strconv.Itoa(productID), reqID)
	return productID, nil
}

func (s *ProductServiceImpl) PartialUpdateProduct(ctx context.Context, product entity.Product) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>product: partila update product started for product id "+strconv.Itoa(product.ID), reqID)

	errResp := s.productRepo.PartialUpdateProduct(ctx, product)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>product: update product completed for product id "+strconv.Itoa(product.ID), reqID)
	return nil
}

func (s *ProductServiceImpl) DeleteProduct(ctx context.Context, productID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>product: delete product started for product id "+productID, reqID)

	errResp := s.productRepo.DeleteProduct(ctx, productID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>product: delete product completed for product id "+productID, reqID)
	return nil
}

func (s *ProductServiceImpl) GetProductbyID(ctx context.Context, productID string) (entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>product: get product started for product id "+productID, reqID)

	product, errResp := s.productRepo.GetProductbyID(ctx, productID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Product{}, errResp
	}

	log.Info("core>service>product: product fetched successfully for product id "+productID, reqID)
	return product, nil
}

func (s *ProductServiceImpl) ListProduct(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Product, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>product: list product started", reqID)

	totalRecords, totalFilteredRecords, productsEntity, errResp := s.productRepo.ListProduct(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>product: list product completed", reqID)
	return totalRecords, totalFilteredRecords, productsEntity, nil
}
