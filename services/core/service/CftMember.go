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

type CftMemberServiceImpl struct {
	cftMemberRepo CftMemberRepo
}

func NewCftMemberServiceImpl(cftMemberRepo CftMemberRepo) (*CftMemberServiceImpl, error) {
	return &CftMemberServiceImpl{
		cftMemberRepo: cftMemberRepo,
	}, nil
}

func (s *CftMemberServiceImpl) CreateCftMember(ctx context.Context, cftMember entity.CftMember) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: create cft member started", reqID)

	cftMemberID, errResp := s.cftMemberRepo.CreateCftMember(ctx, cftMember)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>cftMember: create cft member completed & cft member id is "+strconv.Itoa(cftMemberID), reqID)
	return cftMemberID, nil
}

func (s *CftMemberServiceImpl) PartialUpdateCftMember(ctx context.Context, cftMember entity.CftMember) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: partila update cft member started for cft member id "+strconv.Itoa(cftMember.ID), reqID)

	errResp := s.cftMemberRepo.PartialUpdateCftMember(ctx, cftMember)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>cftMember: update cft member completed for cft member id "+strconv.Itoa(cftMember.ID), reqID)
	return nil
}

func (s *CftMemberServiceImpl) DeleteCftMember(ctx context.Context, cftMemberID string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: delete cft member started for cft member id "+cftMemberID, reqID)

	errResp := s.cftMemberRepo.DeleteCftMember(ctx, cftMemberID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>cftMember: delete cft member completed for cft member id "+cftMemberID, reqID)
	return nil
}

func (s *CftMemberServiceImpl) GetCftMemberbyID(ctx context.Context, cftMemberID string) (entity.CftMember, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: get cft member started for cft member id "+cftMemberID, reqID)

	cftMember, errResp := s.cftMemberRepo.GetCftMemberbyID(ctx, cftMemberID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.CftMember{}, errResp
	}

	log.Info("core>service>cftMember: cft member fetched successfully for cft member id "+cftMemberID, reqID)
	return cftMember, nil
}

func (s *CftMemberServiceImpl) ListCftMember(ctx context.Context, filter *filters.ListFilter) (int, []entity.CftMember, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: cft member list started", reqID)

	totalRecords, cftMembersEntity, errResp := s.cftMemberRepo.ListCftMember(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>cftMember: cft member list completed", reqID)
	return totalRecords, cftMembersEntity, nil
}
