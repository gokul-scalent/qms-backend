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

type ModuleServiceImpl struct {
	moduleRepo ModuleRepo
}

func NewModuleServiceImpl(moduleRepo ModuleRepo) (*ModuleServiceImpl, error) {
	return &ModuleServiceImpl{
		moduleRepo: moduleRepo,
	}, nil
}

func (s *ModuleServiceImpl) CreateModule(ctx context.Context, module entity.Module) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>module: create module started", reqID)

	moduleID, errResp := s.moduleRepo.CreateModule(ctx, module)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>module: create module completed & module id is "+strconv.Itoa(moduleID), reqID)
	return moduleID, nil
}

func (s *ModuleServiceImpl) PartialUpdateModule(ctx context.Context, module entity.Module) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>module: partila update module started for module id "+strconv.Itoa(module.ID), reqID)

	errResp := s.moduleRepo.PartialUpdateModule(ctx, module)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>module: update module completed for module id "+strconv.Itoa(module.ID), reqID)
	return nil
}

func (s *ModuleServiceImpl) GetModulebyID(ctx context.Context, moduleID int) (entity.Module, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>module: get module started for module id "+strconv.Itoa(moduleID), reqID)

	module, errResp := s.moduleRepo.GetModulebyID(ctx, moduleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Module{}, errResp
	}

	log.Info("core>service>module: module fetched successfully for module id "+strconv.Itoa(moduleID), reqID)
	return module, nil
}

func (s *ModuleServiceImpl) ListModule(ctx context.Context, filter *filters.ListFilter) (int, []entity.Module, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>module: module list started", reqID)

	totalRecords, modulesEntity, errResp := s.moduleRepo.ListModule(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>module: module list completed", reqID)
	return totalRecords, modulesEntity, nil
}
