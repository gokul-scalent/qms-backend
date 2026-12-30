package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type GaugeMasterServiceImpl struct {
	gaugeMasterRepo GaugeMasterRepo
}

func NewGaugeMasterServiceImpl(gaugeMasterRepo GaugeMasterRepo) (*GaugeMasterServiceImpl, error) {
	return &GaugeMasterServiceImpl{
		gaugeMasterRepo: gaugeMasterRepo,
	}, nil
}

func (s *GaugeMasterServiceImpl) CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: create gauge master started", reqID)

	loggedInUserID, errResp := loggedInGaugeUser(ctx, reqID)
	if errResp != nil {
		return 0, errResp
	}
	gaugeMaster.CreatedBy = loggedInUserID
	gaugeMaster.UpdatedBy = loggedInUserID

	gaugeMasterID, errResp := s.gaugeMasterRepo.CreateGaugeMaster(ctx, gaugeMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>gaugeMaster: create gauge master completed & gauge master id is "+strconv.Itoa(gaugeMasterID), reqID)
	return gaugeMasterID, nil
}

func (s *GaugeMasterServiceImpl) PartialUpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: partila update gauge master started for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)

	userID, errResp := loggedInGaugeUser(ctx, reqID)
	if errResp != nil {
		return errResp
	}
	gaugeMaster.UpdatedBy = userID
	log.Info("==================>>>>"+fmt.Sprintf("%+v", gaugeMaster), "")
	errResp = s.gaugeMasterRepo.PartialUpdateGaugeMaster(ctx, gaugeMaster)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaster: update gauge master completed for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)
	return nil
}

func (s *GaugeMasterServiceImpl) DeleteGaugeMaster(ctx context.Context, gaugeMasterUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: delete gauge master started for gauge master uuid "+gaugeMasterUUID, reqID)

	errResp := s.gaugeMasterRepo.DeleteGaugeMaster(ctx, gaugeMasterUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>gaugeMaster: delete gauge master completed for gauge master uuid "+gaugeMasterUUID, reqID)
	return nil
}

func (s *GaugeMasterServiceImpl) GetGaugeMasterbyUUID(ctx context.Context, gaugeMasterUUID string) (entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: get gauge master started for gauge master uuid "+gaugeMasterUUID, reqID)

	gaugeMaster, errResp := s.gaugeMasterRepo.GetGaugeMasterbyUUID(ctx, gaugeMasterUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.GaugeMaster{}, errResp
	}

	log.Info("core>service>gaugeMaster: gauge master fetched successfully for gauge master uuid "+gaugeMasterUUID, reqID)
	return gaugeMaster, nil
}

func (s *GaugeMasterServiceImpl) ListGaugeMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>gaugeMaster: gauge master list started", reqID)

	totalRecords, gaugeMastersEntity, errResp := s.gaugeMasterRepo.ListGaugeMaster(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>gaugeMaster: gauge master list completed", reqID)
	return totalRecords, gaugeMastersEntity, nil
}

func loggedInGaugeUser(ctx context.Context, reqID string) (int, errors.Response) {
	session, err := qmsContext.GetSessionFromContext(ctx)
	if err != nil {
		log.Error("failed to get session: "+err.Error(), reqID)
		return 0, errors.ResponseUnauthorizedError("Unauthorized")
	}
	if session.UserID <= 0 {
		return 0, errors.ResponseUnauthorizedError("Invalid user session")
	}
	return session.UserID, nil
}
