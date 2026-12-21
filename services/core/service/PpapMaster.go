package service

import (
	"context"
	"strconv"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type PpapMasterServiceImpl struct {
	ppapMasterRepo PpapMasterRepo
}

func NewPpapMasterServiceImpl(ppapMasterRepo PpapMasterRepo) (*PpapMasterServiceImpl, error) {
	return &PpapMasterServiceImpl{
		ppapMasterRepo: ppapMasterRepo,
	}, nil
}

func (s *PpapMasterServiceImpl) CreatePpapMaster(ctx context.Context, ppapMaster entity.PpapMaster) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapMaster: create ppap master started", reqID)

	ppapMasterID, errResp := s.ppapMasterRepo.CreatePpapMaster(ctx, ppapMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>ppapMaster: create ppap master completed & ppap master id is "+strconv.Itoa(ppapMasterID), reqID)
	return ppapMasterID, nil
}

func (s *PpapMasterServiceImpl) PartialUpdatePpapMaster(ctx context.Context, ppapMaster entity.PpapMaster) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapMaster: partila update ppap master started for ppap master id "+strconv.Itoa(ppapMaster.ID), reqID)

	errResp := s.ppapMasterRepo.PartialUpdatePpapMaster(ctx, ppapMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>ppapMaster: update ppap master completed for ppap master id "+strconv.Itoa(ppapMaster.ID), reqID)
	return nil
}

func (s *PpapMasterServiceImpl) DeletePpapMaster(ctx context.Context, ppapMasterID string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapMaster: delete ppap master started for ppap master id "+ppapMasterID, reqID)

	errResp := s.ppapMasterRepo.DeletePpapMaster(ctx, ppapMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>ppapMaster: delete ppap master completed for ppap master id "+ppapMasterID, reqID)
	return nil
}

func (s *PpapMasterServiceImpl) GetPpapMasterbyID(ctx context.Context, ppapMasterID string) (entity.PpapMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapMaster: get ppap master started for ppap master id "+ppapMasterID, reqID)

	ppapMaster, errResp := s.ppapMasterRepo.GetPpapMasterbyID(ctx, ppapMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.PpapMaster{}, errResp
	}

	log.Info("core>service>ppapMaster: ppap master fetched successfully for ppap master id "+ppapMasterID, reqID)
	return ppapMaster, nil
}

func (s *PpapMasterServiceImpl) ListPpapMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.PpapMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>ppapMaster: ppap master list started", reqID)

	totalRecords, ppapMastersEntity, errResp := s.ppapMasterRepo.ListPpapMaster(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>ppapMaster: ppap master list completed", reqID)
	return totalRecords, ppapMastersEntity, nil
}
