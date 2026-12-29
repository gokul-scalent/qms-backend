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

type DepartmentServiceImpl struct {
	departmentRepo  DepartmentRepo
	commonFunctions CommonFunctionRepo
}

func NewDepartmentServiceImpl(departmentRepo DepartmentRepo, commonFunctions CommonFunctionRepo) (*DepartmentServiceImpl, error) {
	return &DepartmentServiceImpl{
		departmentRepo:  departmentRepo,
		commonFunctions: commonFunctions,
	}, nil
}

func (s *DepartmentServiceImpl) CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: create department started", reqID)

	deptUUID, err := s.commonFunctions.GenerateUUID(ctx, "departments")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add department. Please try again later.")
	}

	department.UUID = deptUUID

	departmentID, errResp := s.departmentRepo.CreateDepartment(ctx, department)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>department: create department completed & department id is "+strconv.Itoa(departmentID), reqID)
	return departmentID, nil
}

func (s *DepartmentServiceImpl) PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: partila update department started for department id "+strconv.Itoa(department.ID), reqID)

	errResp := s.departmentRepo.PartialUpdateDepartment(ctx, department)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>department: update department completed for department id "+strconv.Itoa(department.ID), reqID)
	return nil
}

func (s *DepartmentServiceImpl) DeleteDepartment(ctx context.Context, departmentID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: delete department started for department id "+departmentID, reqID)

	errResp := s.departmentRepo.DeleteDepartment(ctx, departmentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>department: delete department completed for department id "+departmentID, reqID)
	return nil
}

func (s *DepartmentServiceImpl) GetDepartmentbyID(ctx context.Context, departmentID string) (entity.Department, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: get department started for department id "+departmentID, reqID)

	department, errResp := s.departmentRepo.GetDepartmentbyID(ctx, departmentID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.Department{}, errResp
	}

	log.Info("core>service>department: department fetched successfully for department id "+departmentID, reqID)
	return department, nil
}

func (s *DepartmentServiceImpl) ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Department, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>department: department list started", reqID)

	totalRecords, totalFilteredRecords, departmentsEntity, errResp := s.departmentRepo.ListDepartment(ctx, filter)

	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>department: department list completed", reqID)
	return totalRecords, totalFilteredRecords, departmentsEntity, nil
}
