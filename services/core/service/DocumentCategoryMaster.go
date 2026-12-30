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

type DocumentCategoryMasterServiceImpl struct {
	documentCategoryMasterRepo DocumentCategoryMasterRepo
	commonFunctions            CommonFunctionRepo
}

func NewDocumentCategoryMasterServiceImpl(documentCategoryMasterRepo DocumentCategoryMasterRepo, commonFunctions CommonFunctionRepo) (*DocumentCategoryMasterServiceImpl, error) {
	return &DocumentCategoryMasterServiceImpl{
		documentCategoryMasterRepo: documentCategoryMasterRepo,
		commonFunctions:            commonFunctions,
	}, nil
}

func (s *DocumentCategoryMasterServiceImpl) CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: create document category master started", reqID)

	docuCategoryUUID, err := s.commonFunctions.GenerateUUID(ctx, "document_category_master")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add document category. Please try again later.")
	}

	documentCategoryMaster.UUID = docuCategoryUUID

	documentCategoryMasterID, errResp := s.documentCategoryMasterRepo.CreateDocumentCategoryMaster(ctx, documentCategoryMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>documentCategoryMaster: create document category master completed & document category master id is "+strconv.Itoa(documentCategoryMasterID), reqID)
	return documentCategoryMasterID, nil
}

func (s *DocumentCategoryMasterServiceImpl) PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: partila update document category master started for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)

	errResp := s.documentCategoryMasterRepo.PartialUpdateDocumentCategoryMaster(ctx, documentCategoryMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>documentCategoryMaster: update document category master completed for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)
	return nil
}

func (s *DocumentCategoryMasterServiceImpl) DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: delete document category master started for document category master id "+documentCategoryMasterID, reqID)

	errResp := s.documentCategoryMasterRepo.DeleteDocumentCategoryMaster(ctx, documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>documentCategoryMaster: delete document category master completed for document category master id "+documentCategoryMasterID, reqID)
	return nil
}

func (s *DocumentCategoryMasterServiceImpl) GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID string) (entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: get document category master started for document category master id "+documentCategoryMasterID, reqID)

	documentCategoryMaster, errResp := s.documentCategoryMasterRepo.GetDocumentCategoryMasterbyID(ctx, documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DocumentCategoryMaster{}, errResp
	}

	log.Info("core>service>documentCategoryMaster: document category master fetched successfully for document category master id "+documentCategoryMasterID, reqID)
	return documentCategoryMaster, nil
}

func (s *DocumentCategoryMasterServiceImpl) ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: document category master list started", reqID)

	totalRecords, totalFilteredRecords, documentCategoryMastersEntity, errResp := s.documentCategoryMasterRepo.ListDocumentCategoryMaster(ctx, filter)

	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>documentCategoryMaster: document category master list completed", reqID)
	return totalRecords, totalFilteredRecords, documentCategoryMastersEntity, nil
}
