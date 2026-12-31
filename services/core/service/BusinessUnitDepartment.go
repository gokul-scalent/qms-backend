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

type BusinessUnitDepartmentServiceImpl struct {
	businessUnitDepartmentRepo BusinessUnitDepartmentRepo
}

func NewBusinessUnitDepartmentServiceImpl(businessUnitDepartmentRepo BusinessUnitDepartmentRepo) (*BusinessUnitDepartmentServiceImpl, error) {
	return &BusinessUnitDepartmentServiceImpl{
		businessUnitDepartmentRepo: businessUnitDepartmentRepo,
	}, nil
}

func (s *BusinessUnitDepartmentServiceImpl) CreateBusinessUnitDepartment(ctx context.Context, businessUnitDepartment entity.BusinessUnitDepartment) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: create business unit department started", reqID)

	businessUnitDepartmentID, errResp := s.businessUnitDepartmentRepo.CreateBusinessUnitDepartment(ctx, businessUnitDepartment)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>businessUnitDepartment: create business unit department completed & business unit department id is "+strconv.Itoa(businessUnitDepartmentID), reqID)
	return businessUnitDepartmentID, nil
}

func (s *BusinessUnitDepartmentServiceImpl) PartialUpdateBusinessUnitDepartment(ctx context.Context, bud entity.BusinessUnitDepartment) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: partial update started for "+bud.UUID, reqID)

	if errResp := s.businessUnitDepartmentRepo.PartialUpdateBusinessUnitDepartment(ctx, bud); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	return nil
}

func (s *BusinessUnitDepartmentServiceImpl) UpdateBusinessUnitDepartment(ctx context.Context, bud entity.BusinessUnitDepartment) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: update started for "+bud.UUID, reqID)

	if errResp := s.businessUnitDepartmentRepo.UpdateBusinessUnitDepartment(ctx, bud); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	return nil
}

func (s *BusinessUnitDepartmentServiceImpl) DeleteBusinessUnitDepartment(ctx context.Context, budUUID string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: delete started for "+budUUID, reqID)

	if errResp := s.businessUnitDepartmentRepo.DeleteBusinessUnitDepartment(ctx, budUUID); errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}
	return nil
}

func (s *BusinessUnitDepartmentServiceImpl) GetBusinessUnitDepartmentbyID(ctx context.Context, budUUID string) (entity.BusinessUnitDepartment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: get started for "+budUUID, reqID)

	bud, errResp := s.businessUnitDepartmentRepo.GetBusinessUnitDepartmentbyID(ctx, budUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnitDepartment{}, errResp
	}
	return bud, nil
}

func (s *BusinessUnitDepartmentServiceImpl) ListBusinessUnitDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.BusinessUnitDepartment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnitDepartment: list started", reqID)

	total, filtered, list, errResp := s.businessUnitDepartmentRepo.ListBusinessUnitDepartment(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}
	return total, filtered, list, nil
}
