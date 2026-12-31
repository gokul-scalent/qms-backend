package service

import (
	"context"
	"strconv"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	tmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type StateServiceImpl struct {
	stateRepo StateRepo
}

func NewStateServiceImpl(stateRepo StateRepo) (*StateServiceImpl, error) {
	return &StateServiceImpl{
		stateRepo: stateRepo,
	}, nil
}

func (s *StateServiceImpl) GetStatebyID(ctx context.Context, stateID int) (entity.State, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>state: get state started for state id "+strconv.Itoa(stateID), reqID)

	state, errResp := s.stateRepo.GetStatebyID(ctx, stateID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.State{}, errResp
	}

	log.Info("core>service>state: state fetched successfully for state id "+strconv.Itoa(stateID), reqID)
	return state, nil
}

func (s *StateServiceImpl) ListState(ctx context.Context, filter *filters.ListFilter) (int, []entity.State, errors.Response) {
	reqID, _ := tmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>state: state list started", reqID)

	filterCount, statesEntity, errResp := s.stateRepo.ListState(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>state: state list completed", reqID)
	return filterCount, statesEntity, nil
}
