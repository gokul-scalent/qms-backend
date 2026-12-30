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

type ManufacturingLineServiceImpl struct {
	manufacturingLineRepo ManufacturingLineRepo
	commonFunctions       CommonFunctionRepo
}

func NewManufacturingLineServiceImpl(manufacturingLineRepo ManufacturingLineRepo, commonFunctions CommonFunctionRepo) (*ManufacturingLineServiceImpl, error) {
	return &ManufacturingLineServiceImpl{
		manufacturingLineRepo: manufacturingLineRepo,
		commonFunctions:       commonFunctions,
	}, nil
}

func (s *ManufacturingLineServiceImpl) CreateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>manufacturingLine: create manufacturing line started", reqID)

	manufacturingLineUUID, err := s.commonFunctions.GenerateUUID(ctx, "manufacturing_lines")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add manufacturing line. Please try again later.")
	}

	manufacturingLine.UUID = manufacturingLineUUID

	manufacturingLineID, errResp := s.manufacturingLineRepo.CreateManufacturingLine(ctx, manufacturingLine)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>manufacturingLine: create manufacturing line completed & manufacturing line id is "+strconv.Itoa(manufacturingLineID), reqID)
	return manufacturingLineID, nil
}

func (s *ManufacturingLineServiceImpl) PartialUpdateManufacturingLine(ctx context.Context, manufacturingLine entity.ManufacturingLine) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>manufacturingLine: partila update manufacturing line started for manufacturing line id "+strconv.Itoa(manufacturingLine.ID), reqID)

	errResp := s.manufacturingLineRepo.PartialUpdateManufacturingLine(ctx, manufacturingLine)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>manufacturingLine: update manufacturing line completed for manufacturing line id "+strconv.Itoa(manufacturingLine.ID), reqID)
	return nil
}

func (s *ManufacturingLineServiceImpl) DeleteManufacturingLine(ctx context.Context, manufacturingLineID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>manufacturingLine: delete manufacturing line started for manufacturing line id "+manufacturingLineID, reqID)

	errResp := s.manufacturingLineRepo.DeleteManufacturingLine(ctx, manufacturingLineID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>manufacturingLine: delete manufacturing line completed for manufacturing line id "+manufacturingLineID, reqID)
	return nil
}

func (s *ManufacturingLineServiceImpl) GetManufacturingLinebyID(ctx context.Context, manufacturingLineID string) (entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>manufacturingLine: get manufacturing line started for manufacturing line id "+manufacturingLineID, reqID)

	manufacturingLine, errResp := s.manufacturingLineRepo.GetManufacturingLinebyID(ctx, manufacturingLineID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.ManufacturingLine{}, errResp
	}

	log.Info("core>service>manufacturingLine: manufacturing line fetched successfully for manufacturing line id "+manufacturingLineID, reqID)
	return manufacturingLine, nil
}

func (s *ManufacturingLineServiceImpl) ListManufacturingLine(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.ManufacturingLine, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>manufacturingLine: manufacturing line list started", reqID)

	totalRecords, totalFilteredRecords, manufacturingLinesEntity, errResp := s.manufacturingLineRepo.ListManufacturingLine(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>manufacturingLine: manufacturing line list completed", reqID)
	return totalRecords, totalFilteredRecords, manufacturingLinesEntity, nil
}
