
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

type GaugeMaintenancePlanServiceImpl struct {
	gaugeMaintenancePlanRepo GaugeMaintenancePlanRepo
}

func NewGaugeMaintenancePlanServiceImpl(gaugeMaintenancePlanRepo GaugeMaintenancePlanRepo) (*GaugeMaintenancePlanServiceImpl, error) {
	return &GaugeMaintenancePlanServiceImpl{
    gaugeMaintenancePlanRepo: gaugeMaintenancePlanRepo,
    }, nil
}


func (s *GaugeMaintenancePlanServiceImpl) CreateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: create gauge maintenance plan started", reqID)

	gaugeMaintenancePlanID,errResp := s.gaugeMaintenancePlanRepo.CreateGaugeMaintenancePlan(ctx, gaugeMaintenancePlan)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0,errResp
	}

	log.Info("core>service>gaugeMaintenancePlan: create gauge maintenance plan completed & gauge maintenance plan id is "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	return gaugeMaintenancePlanID,nil
}



func (s *GaugeMaintenancePlanServiceImpl) PartialUpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: partila update gauge maintenance plan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)

	errResp := s.gaugeMaintenancePlanRepo.PartialUpdateGaugeMaintenancePlan(ctx, gaugeMaintenancePlan)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaintenancePlan: update gauge maintenance plan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)
	return nil
}

	

func (s *GaugeMaintenancePlanServiceImpl) UpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: update gauge maintenance plan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)

	errResp := s.gaugeMaintenancePlanRepo.UpdateGaugeMaintenancePlan(ctx, gaugeMaintenancePlan)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaintenancePlan: update gauge maintenance plan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)
	return nil
}

	

func (s *GaugeMaintenancePlanServiceImpl) DeleteGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlanID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: delete gauge maintenance plan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)

	
	errResp := s.gaugeMaintenancePlanRepo.DeleteGaugeMaintenancePlan(ctx, gaugeMaintenancePlanID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaintenancePlan: delete gauge maintenance plan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	return nil
}

	

func (s *GaugeMaintenancePlanServiceImpl) GetGaugeMaintenancePlanbyID(ctx context.Context, gaugeMaintenancePlanID int) (entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: get gauge maintenance plan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)

	gaugeMaintenancePlan, errResp := s.gaugeMaintenancePlanRepo.GetGaugeMaintenancePlanbyID(ctx, gaugeMaintenancePlanID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaintenancePlan{}, errResp
	}

	
	log.Info("core>service>gaugeMaintenancePlan: gauge maintenance plan fetched successfully for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	return gaugeMaintenancePlan, nil
}

	

func (s *GaugeMaintenancePlanServiceImpl) ListGaugeMaintenancePlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaintenancePlan: gauge maintenance plan list started", reqID)

	totalRecords, gaugeMaintenancePlansEntity, errResp := s.gaugeMaintenancePlanRepo.ListGaugeMaintenancePlan(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>gaugeMaintenancePlan: gauge maintenance plan list completed", reqID)
	return totalRecords, gaugeMaintenancePlansEntity, nil
}

