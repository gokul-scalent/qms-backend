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

type RolesServiceImpl struct {
	rolesRepo RolesRepo
}

func NewRolesServiceImpl(rolesRepo RolesRepo) (*RolesServiceImpl, error) {
	return &RolesServiceImpl{
		rolesRepo: rolesRepo,
	}, nil
}

func (s *RolesServiceImpl) CreateRole(ctx context.Context, role entity.Role) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>role: create role started", reqID)

	roleID, errResp := s.rolesRepo.CreateRole(ctx, role)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>role: create role completed & role id is "+strconv.Itoa(roleID), reqID)
	return roleID, nil
}

func (s *RolesServiceImpl) PartialUpdateRole(ctx context.Context, role entity.Role) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>role: partila update role started for role id "+strconv.Itoa(role.ID), reqID)

	errResp := s.rolesRepo.PartialUpdateRole(ctx, role)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>role: update role completed for role id "+strconv.Itoa(role.ID), reqID)
	return nil
}

func (s *RolesServiceImpl) DeleteRole(ctx context.Context, roleID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>role: delete role started for role id "+strconv.Itoa(roleID), reqID)

	errResp := s.rolesRepo.DeleteRole(ctx, roleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>role: delete role completed for role id "+strconv.Itoa(roleID), reqID)
	return nil
}

func (s *RolesServiceImpl) GetRolebyID(ctx context.Context, roleID int) (entity.Role, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>role: get role started for role id "+strconv.Itoa(roleID), reqID)

	role, errResp := s.rolesRepo.GetRolebyID(ctx, roleID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Role{}, errResp
	}

	log.Info("core>service>role: role fetched successfully for role id "+strconv.Itoa(roleID), reqID)
	return role, nil
}

func (s *RolesServiceImpl) ListRole(ctx context.Context, filter *filters.ListFilter) (int, []entity.Role, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>role: role list started", reqID)

	totalRecords, rolesEntity, errResp := s.rolesRepo.ListRole(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>role: role list completed", reqID)
	return totalRecords, rolesEntity, nil
}
