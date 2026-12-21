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

type DepartmentServiceImpl struct {
	departmentRepo DepartmentRepo
}

func NewDepartmentServiceImpl(departmentRepo DepartmentRepo) (*DepartmentServiceImpl, error) {
	return &DepartmentServiceImpl{
		departmentRepo: departmentRepo,
	}, nil
}

func (s *DepartmentServiceImpl) CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: create department started", reqID)

	departmentID, errResp := s.departmentRepo.CreateDepartment(ctx, department)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>department: create department completed & department id is "+strconv.Itoa(departmentID), reqID)
	return departmentID, nil
}

func (s *DepartmentServiceImpl) PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: partila update department started for department id "+strconv.Itoa(department.ID), reqID)

	errResp := s.departmentRepo.PartialUpdateDepartment(ctx, department)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>department: update department completed for department id "+strconv.Itoa(department.ID), reqID)
	return nil
}

func (s *DepartmentServiceImpl) DeleteDepartment(ctx context.Context, departmentID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: delete department started for department id "+strconv.Itoa(departmentID), reqID)

	errResp := s.departmentRepo.DeleteDepartment(ctx, departmentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>department: delete department completed for department id "+strconv.Itoa(departmentID), reqID)
	return nil
}

func (s *DepartmentServiceImpl) GetDepartmentbyID(ctx context.Context, departmentID int) (entity.Department, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: get department started for department id "+strconv.Itoa(departmentID), reqID)

	department, errResp := s.departmentRepo.GetDepartmentbyID(ctx, departmentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Department{}, errResp
	}

	log.Info("core>service>department: department fetched successfully for department id "+strconv.Itoa(departmentID), reqID)
	return department, nil
}

func (s *DepartmentServiceImpl) ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, []entity.Department, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: department list started", reqID)

	totalRecords, departmentsEntity, errResp := s.departmentRepo.ListDepartment(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>department: department list completed", reqID)
	return totalRecords, departmentsEntity, nil
}
