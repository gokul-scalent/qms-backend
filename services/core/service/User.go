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

type UserServiceImpl struct {
	userRepo UserRepo
}

func NewUserServiceImpl(userRepo UserRepo) (*UserServiceImpl, error) {
	return &UserServiceImpl{
		userRepo: userRepo,
	}, nil
}

func (s *UserServiceImpl) CreateUser(ctx context.Context, user entity.User) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: create user started", reqID)

	userID, errResp := s.userRepo.CreateUser(ctx, user)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>user: create user completed & user id is "+strconv.Itoa(userID), reqID)
	return userID, nil
}

func (s *UserServiceImpl) PartialUpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)

	errResp := s.userRepo.PartialUpdateUser(ctx, user)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	return nil
}

func (s *UserServiceImpl) GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: get user started for user id "+strconv.Itoa(userID), reqID)

	user, errResp := s.userRepo.GetUserbyID(ctx, userID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.User{}, errResp
	}

	log.Info("core>service>user: user fetched successfully for user id "+strconv.Itoa(userID), reqID)
	return user, nil
}

func (s *UserServiceImpl) ListUser(ctx context.Context, filter *filters.ListFilter) (int, []entity.User, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: user list started", reqID)

	totalRecords, usersEntity, errResp := s.userRepo.ListUser(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, nil, errResp
	}

	log.Info("core>service>user: user list completed", reqID)
	return totalRecords, usersEntity, nil
}
