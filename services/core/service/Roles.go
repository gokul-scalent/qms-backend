package service

import (
	"context"

	"github.com/scalent.io/qms-backend/apimodel"
	"github.com/scalent.io/qms-backend/internal/converter"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type RolesServiceImpl struct {
	Repo RolesRepo
}

func NewRolesServiceImpl(repo RolesRepo) *RolesServiceImpl {
	return &RolesServiceImpl{Repo: repo}
}

func (s *RolesServiceImpl) GetAllRoles(ctx context.Context) ([]apimodel.RoleResponse, errors.Response) {
	reqID, _ := projectContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>roles: GetAllRoles started", reqID)

	roles, errResp := s.Repo.GetAllRoles(ctx)
	if errResp != nil {
		return nil, errResp
	}

	responses := converter.RolesToRoleResponses(roles)

	log.Info("core>service>roles: GetAllRoles completed", reqID)
	return responses, nil
}
