package service

import (
	"context"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
	"strconv"
)

type DocumentCategoryMasterServiceImpl struct {
	documentCategoryMasterRepo DocumentCategoryMasterRepo
}

func NewDocumentCategoryMasterServiceImpl(documentCategoryMasterRepo DocumentCategoryMasterRepo) (*DocumentCategoryMasterServiceImpl, error) {
	return &DocumentCategoryMasterServiceImpl{
		documentCategoryMasterRepo: documentCategoryMasterRepo,
	}, nil
}

func (s *DocumentCategoryMasterServiceImpl) CreateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: create document category master started", reqID)

	documentCategoryMasterID, errResp := s.documentCategoryMasterRepo.CreateDocumentCategoryMaster(ctx, documentCategoryMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>documentCategoryMaster: create document category master completed & document category master id is "+strconv.Itoa(documentCategoryMasterID), reqID)
	return documentCategoryMasterID, nil
}

func (s *DocumentCategoryMasterServiceImpl) PartialUpdateDocumentCategoryMaster(ctx context.Context, documentCategoryMaster entity.DocumentCategoryMaster) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: partila update document category master started for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)

	errResp := s.documentCategoryMasterRepo.PartialUpdateDocumentCategoryMaster(ctx, documentCategoryMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>documentCategoryMaster: update document category master completed for document category master id "+strconv.Itoa(documentCategoryMaster.ID), reqID)
	return nil
}

func (s *DocumentCategoryMasterServiceImpl) DeleteDocumentCategoryMaster(ctx context.Context, documentCategoryMasterID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: delete document category master started for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)

	errResp := s.documentCategoryMasterRepo.DeleteDocumentCategoryMaster(ctx, documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>documentCategoryMaster: delete document category master completed for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	return nil
}

func (s *DocumentCategoryMasterServiceImpl) GetDocumentCategoryMasterbyID(ctx context.Context, documentCategoryMasterID int) (entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: get document category master started for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)

	documentCategoryMaster, errResp := s.documentCategoryMasterRepo.GetDocumentCategoryMasterbyID(ctx, documentCategoryMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DocumentCategoryMaster{}, errResp
	}

	log.Info("core>service>documentCategoryMaster: document category master fetched successfully for document category master id "+strconv.Itoa(documentCategoryMasterID), reqID)
	return documentCategoryMaster, nil
}

func (s *DocumentCategoryMasterServiceImpl) ListDocumentCategoryMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.DocumentCategoryMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>documentCategoryMaster: document category master list started", reqID)

	totalRecords, documentCategoryMastersEntity, errResp := s.documentCategoryMasterRepo.ListDocumentCategoryMaster(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>documentCategoryMaster: document category master list completed", reqID)
	return totalRecords, documentCategoryMastersEntity, nil
}
