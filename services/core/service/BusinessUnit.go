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

type BusinessUnitServiceImpl struct {
	businessUnitRepo BusinessUnitRepo
}

func NewBusinessUnitServiceImpl(businessUnitRepo BusinessUnitRepo) (*BusinessUnitServiceImpl, error) {
	return &BusinessUnitServiceImpl{
		businessUnitRepo: businessUnitRepo,
	}, nil
}

func (s *BusinessUnitServiceImpl) CreateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnit: create business unit started", reqID)

	businessUnitID, errResp := s.businessUnitRepo.CreateBusinessUnit(ctx, businessUnit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>businessUnit: create business unit completed & business unit id is "+strconv.Itoa(businessUnitID), reqID)
	return businessUnitID, nil
}

func (s *BusinessUnitServiceImpl) PartialUpdateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnit: partila update business unit started for business unit id "+strconv.FormatInt(businessUnit.ID, 10), reqID)

	errResp := s.businessUnitRepo.PartialUpdateBusinessUnit(ctx, businessUnit)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>businessUnit: update business unit completed for business unit id "+strconv.FormatInt(businessUnit.ID, 10), reqID)
	return nil
}

func (s *BusinessUnitServiceImpl) DeleteBusinessUnit(ctx context.Context, businessUnitID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnit: delete business unit started for business unit id "+strconv.Itoa(businessUnitID), reqID)

	errResp := s.businessUnitRepo.DeleteBusinessUnit(ctx, businessUnitID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>businessUnit: delete business unit completed for business unit id "+strconv.Itoa(businessUnitID), reqID)
	return nil
}

func (s *BusinessUnitServiceImpl) GetBusinessUnitbyID(ctx context.Context, businessUnitID int) (entity.BusinessUnit, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnit: get business unit started for business unit id "+strconv.Itoa(businessUnitID), reqID)

	businessUnit, errResp := s.businessUnitRepo.GetBusinessUnitbyID(ctx, businessUnitID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.BusinessUnit{}, errResp
	}

	log.Info("core>service>businessUnit: business unit fetched successfully for business unit id "+strconv.Itoa(businessUnitID), reqID)
	return businessUnit, nil
}

func (s *BusinessUnitServiceImpl) ListBusinessUnit(ctx context.Context, filter *filters.ListFilter) (int, []entity.BusinessUnit, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>businessUnit: business unit list started", reqID)

	totalRecords, businessUnitsEntity, errResp := s.businessUnitRepo.ListBusinessUnit(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>businessUnit: business unit list completed", reqID)
	return totalRecords, businessUnitsEntity, nil
}
