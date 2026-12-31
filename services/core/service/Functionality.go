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

type FunctionalityServiceImpl struct {
	functionalityRepo FunctionalityRepo
}

func NewFunctionalityServiceImpl(functionalityRepo FunctionalityRepo) (*FunctionalityServiceImpl, error) {
	return &FunctionalityServiceImpl{
		functionalityRepo: functionalityRepo,
	}, nil
}

func (s *FunctionalityServiceImpl) CreateFunctionality(ctx context.Context, functionality entity.Functionality) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>functionality: create functionality started", reqID)

	functionalityID, errResp := s.functionalityRepo.CreateFunctionality(ctx, functionality)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>functionality: create functionality completed & functionality id is "+strconv.Itoa(functionalityID), reqID)
	return functionalityID, nil
}

func (s *FunctionalityServiceImpl) PartialUpdateFunctionality(ctx context.Context, functionality entity.Functionality) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>functionality: partila update functionality started for functionality id "+strconv.Itoa(functionality.ID), reqID)

	errResp := s.functionalityRepo.PartialUpdateFunctionality(ctx, functionality)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>functionality: update functionality completed for functionality id "+strconv.Itoa(functionality.ID), reqID)
	return nil
}

func (s *FunctionalityServiceImpl) GetFunctionalitybyID(ctx context.Context, functionalityID int) (entity.Functionality, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>functionality: get functionality started for functionality id "+strconv.Itoa(functionalityID), reqID)

	functionality, errResp := s.functionalityRepo.GetFunctionalitybyID(ctx, functionalityID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Functionality{}, errResp
	}

	log.Info("core>service>functionality: functionality fetched successfully for functionality id "+strconv.Itoa(functionalityID), reqID)
	return functionality, nil
}

func (s *FunctionalityServiceImpl) ListFunctionality(ctx context.Context, filter *filters.ListFilter) (int, []entity.Functionality, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>functionality: functionality list started", reqID)

	totalRecords, functionalitysEntity, errResp := s.functionalityRepo.ListFunctionality(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>functionality: functionality list completed", reqID)
	return totalRecords, functionalitysEntity, nil
}
