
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

type GaugeMasterServiceImpl struct {
	gaugeMasterRepo GaugeMasterRepo
}

func NewGaugeMasterServiceImpl(gaugeMasterRepo GaugeMasterRepo) (*GaugeMasterServiceImpl, error) {
	return &GaugeMasterServiceImpl{
    gaugeMasterRepo: gaugeMasterRepo,
    }, nil
}


func (s *GaugeMasterServiceImpl) CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: create gauge master started", reqID)

	gaugeMasterID,errResp := s.gaugeMasterRepo.CreateGaugeMaster(ctx, gaugeMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0,errResp
	}

	log.Info("core>service>gaugeMaster: create gauge master completed & gauge master id is "+strconv.Itoa(gaugeMasterID), reqID)
	return gaugeMasterID,nil
}



func (s *GaugeMasterServiceImpl) PartialUpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: partila update gauge master started for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)

	errResp := s.gaugeMasterRepo.PartialUpdateGaugeMaster(ctx, gaugeMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaster: update gauge master completed for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)
	return nil
}

	

func (s *GaugeMasterServiceImpl) UpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: update gauge master started for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)

	errResp := s.gaugeMasterRepo.UpdateGaugeMaster(ctx, gaugeMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaster: update gauge master completed for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)
	return nil
}

	

func (s *GaugeMasterServiceImpl) DeleteGaugeMaster(ctx context.Context, gaugeMasterID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: delete gauge master started for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)

	
	errResp := s.gaugeMasterRepo.DeleteGaugeMaster(ctx, gaugeMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaster: delete gauge master completed for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)
	return nil
}

	

func (s *GaugeMasterServiceImpl) GetGaugeMasterbyID(ctx context.Context, gaugeMasterID int) (entity.GaugeMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: get gauge master started for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)

	gaugeMaster, errResp := s.gaugeMasterRepo.GetGaugeMasterbyID(ctx, gaugeMasterID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	
	log.Info("core>service>gaugeMaster: gauge master fetched successfully for gauge master id "+strconv.Itoa(gaugeMasterID), reqID)
	return gaugeMaster, nil
}

	

func (s *GaugeMasterServiceImpl) ListGaugeMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaster, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: gauge master list started", reqID)

	totalRecords, gaugeMastersEntity, errResp := s.gaugeMasterRepo.ListGaugeMaster(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>gaugeMaster: gauge master list completed", reqID)
	return totalRecords, gaugeMastersEntity, nil
}

