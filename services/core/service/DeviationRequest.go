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

type DeviationRequestServiceImpl struct {
	deviationRequestRepo DeviationRequestRepo
}

func NewDeviationRequestServiceImpl(deviationRequestRepo DeviationRequestRepo) (*DeviationRequestServiceImpl, error) {
	return &DeviationRequestServiceImpl{
		deviationRequestRepo: deviationRequestRepo,
	}, nil
}

func (s *DeviationRequestServiceImpl) CreateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: create deviation request started", reqID)

	deviationRequestID, errResp := s.deviationRequestRepo.CreateDeviationRequest(ctx, deviationRequest)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>deviationRequest: create deviation request completed & deviation request id is "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequestID, nil
}

func (s *DeviationRequestServiceImpl) PartialUpdateDeviationRequest(ctx context.Context, deviationRequest entity.DeviationRequest) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: partila update deviation request started for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)

	errResp := s.deviationRequestRepo.PartialUpdateDeviationRequest(ctx, deviationRequest)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>deviationRequest: update deviation request completed for deviation request id "+strconv.Itoa(deviationRequest.ID), reqID)
	return nil
}

func (s *DeviationRequestServiceImpl) DeleteDeviationRequest(ctx context.Context, deviationRequestID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: delete deviation request started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	errResp := s.deviationRequestRepo.DeleteDeviationRequest(ctx, deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>deviationRequest: delete deviation request completed for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return nil
}

func (s *DeviationRequestServiceImpl) GetDeviationRequestbyID(ctx context.Context, deviationRequestID int) (entity.DeviationRequest, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: get deviation request started for deviation request id "+strconv.Itoa(deviationRequestID), reqID)

	deviationRequest, errResp := s.deviationRequestRepo.GetDeviationRequestbyID(ctx, deviationRequestID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.DeviationRequest{}, errResp
	}

	log.Info("core>service>deviationRequest: deviation request fetched successfully for deviation request id "+strconv.Itoa(deviationRequestID), reqID)
	return deviationRequest, nil
}

func (s *DeviationRequestServiceImpl) ListDeviationRequest(ctx context.Context, filter *filters.ListFilter) (int, []entity.DeviationRequest, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>deviationRequest: deviation request list started", reqID)

	totalRecords, deviationRequestsEntity, errResp := s.deviationRequestRepo.ListDeviationRequest(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>deviationRequest: deviation request list completed", reqID)
	return totalRecords, deviationRequestsEntity, nil
}
