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

type CftMemberServiceImpl struct {
	cftMemberRepo   CftMemberRepo
	commonFunctions CommonFunctionRepo
}

func NewCftMemberServiceImpl(cftMemberRepo CftMemberRepo, commonFunctions CommonFunctionRepo) (*CftMemberServiceImpl, error) {
	return &CftMemberServiceImpl{
		cftMemberRepo:   cftMemberRepo,
		commonFunctions: commonFunctions,
	}, nil
}

// getSessionUserID returns the acting user's ID from the session in ctx.
// A missing session yields 440; a wrong session type or a non-positive
// UserID yields 401. Messages are generic; the real cause is logged.
func getSessionUserID(ctx context.Context, reqID string) (int, errors.Response) {
	session, err := qmsContext.GetSessionFromContext(ctx)
	if err != nil {
		log.Error("core>service>cftMember: failed to get session: "+err.Error(), reqID)
		if err.Error() == qmsContext.ERR_NO_VAL_SESSION {
			return 0, errors.ResponseLoginTimeoutError("session expired or missing. Please log in again.")
		}
		return 0, errors.ResponseUnauthorizedError("invalid session. Please log in again.")
	}
	if session.UserID <= 0 {
		log.Error("core>service>cftMember: session has invalid user id", reqID)
		return 0, errors.ResponseUnauthorizedError("invalid session. Please log in again.")
	}
	return session.UserID, nil
}

func (s *CftMemberServiceImpl) CreateCftMember(ctx context.Context, cftMember entity.CftMember) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: create cft member started", reqID)

	userID, sessErr := getSessionUserID(ctx, reqID)
	if sessErr != nil {
		return 0, sessErr
	}

	cftUUID, err := s.commonFunctions.GenerateUUID(ctx, "cft_members")
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("Unable to add CFT member. Please try again later.")
	}

	cftMemberID, errResp := s.cftMemberRepo.CreateCftMember(ctx, cftMember, userID, cftUUID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>cftMember: create cft member completed & cft member id is "+strconv.Itoa(cftMemberID), reqID)
	return cftMemberID, nil
}

func (s *CftMemberServiceImpl) PartialUpdateCftMember(ctx context.Context, cftMember entity.CftMember) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: partila update cft member started for cft member id "+strconv.Itoa(cftMember.ID), reqID)

	userID, sessErr := getSessionUserID(ctx, reqID)
	if sessErr != nil {
		return sessErr
	}
	cftMember.UpdatedBy = userID

	errResp := s.cftMemberRepo.PartialUpdateCftMember(ctx, cftMember)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>cftMember: update cft member completed for cft member id "+strconv.Itoa(cftMember.ID), reqID)
	return nil
}

func (s *CftMemberServiceImpl) GetCftMemberbyID(ctx context.Context, cftMemberID int) (entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: get cft member started for cft member id "+strconv.Itoa(cftMemberID), reqID)

	cftMember, errResp := s.cftMemberRepo.GetCftMemberbyID(ctx, cftMemberID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.CftMember{}, errResp
	}

	log.Info("core>service>cftMember: cft member fetched successfully for cft member id "+strconv.Itoa(cftMemberID), reqID)
	return cftMember, nil
}

func (s *CftMemberServiceImpl) ListCftMember(ctx context.Context, filter *filters.ListFilter) (int, []entity.CftMember, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>cftMember: cft member list started", reqID)

	totalRecords, cftMembersEntity, errResp := s.cftMemberRepo.ListCftMember(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>cftMember: cft member list completed", reqID)
	return totalRecords, cftMembersEntity, nil
}
