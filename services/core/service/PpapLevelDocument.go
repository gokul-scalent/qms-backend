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

type PpapLevelDocumentServiceImpl struct {
	ppapLevelDocumentRepo PpapLevelDocumentRepo
	commonFunctions       CommonFunctionRepo
}

func NewPpapLevelDocumentServiceImpl(
	ppapLevelDocumentRepo PpapLevelDocumentRepo,
	commonFunctions CommonFunctionRepo,
) (*PpapLevelDocumentServiceImpl, error) {
	return &PpapLevelDocumentServiceImpl{
		ppapLevelDocumentRepo: ppapLevelDocumentRepo,
		commonFunctions:       commonFunctions,
	}, nil
}

func (s *PpapLevelDocumentServiceImpl) CreatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: create ppap level document started", reqID)

	ppapLevelDocumentUUID, err := s.commonFunctions.GenerateUUID(ctx, "ppap_level_documents")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add PPAP level document. Please try again later.")
	}

	ppapLevelDocument.UUID = ppapLevelDocumentUUID

	ppapLevelDocumentID, errResp := s.ppapLevelDocumentRepo.CreatePpapLevelDocument(ctx, ppapLevelDocument)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>ppapLevelDocument: create ppap level document completed & ppap level document id is "+strconv.Itoa(ppapLevelDocumentID), reqID)
	return ppapLevelDocumentID, nil
}

func (s *PpapLevelDocumentServiceImpl) PartialUpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: partial update started for uuid "+ppapLevelDocument.UUID, reqID)

	errResp := s.ppapLevelDocumentRepo.PartialUpdatePpapLevelDocument(ctx, ppapLevelDocument)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>ppapLevelDocument: partial update completed for uuid "+ppapLevelDocument.UUID, reqID)
	return nil
}

func (s *PpapLevelDocumentServiceImpl) UpdatePpapLevelDocument(ctx context.Context, ppapLevelDocument entity.PpapLevelDocument) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: update started for uuid "+ppapLevelDocument.UUID, reqID)

	errResp := s.ppapLevelDocumentRepo.UpdatePpapLevelDocument(ctx, ppapLevelDocument)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>ppapLevelDocument: update completed for uuid "+ppapLevelDocument.UUID, reqID)
	return nil
}

func (s *PpapLevelDocumentServiceImpl) DeletePpapLevelDocument(ctx context.Context, ppapLevelDocumentUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: delete started for uuid "+ppapLevelDocumentUUID, reqID)

	errResp := s.ppapLevelDocumentRepo.DeletePpapLevelDocument(ctx, ppapLevelDocumentUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>ppapLevelDocument: delete completed for uuid "+ppapLevelDocumentUUID, reqID)
	return nil
}

func (s *PpapLevelDocumentServiceImpl) GetPpapLevelDocumentbyID(ctx context.Context, ppapLevelDocumentUUID string) (entity.PpapLevelDocument, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: get started for uuid "+ppapLevelDocumentUUID, reqID)

	ppapLevelDocument, errResp := s.ppapLevelDocumentRepo.GetPpapLevelDocumentbyID(ctx, ppapLevelDocumentUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.PpapLevelDocument{}, errResp
	}

	log.Info("core>service>ppapLevelDocument: fetched successfully for uuid "+ppapLevelDocumentUUID, reqID)
	return ppapLevelDocument, nil
}

func (s *PpapLevelDocumentServiceImpl) ListPpapLevelDocument(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.PpapLevelDocument, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapLevelDocument: list started", reqID)

	totalRecords, totalFilteredRecords, ppapLevelDocumentsEntity, errResp := s.ppapLevelDocumentRepo.ListPpapLevelDocument(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>ppapLevelDocument: list completed", reqID)
	return totalRecords, totalFilteredRecords, ppapLevelDocumentsEntity, nil
}
