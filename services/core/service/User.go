package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/filters"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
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

func validateUserRoles(roles []entity.Role) errors.Response {
	if len(roles) == 0 {
		return errors.ResponseBadRequestError("At least one role is required")
	}

	seen := make(map[int]bool)

	for _, role := range roles {
		if role.ID <= 0 {
			return errors.ResponseBadRequestError("Invalid role ID")
		}

		if seen[role.ID] {
			return errors.ResponseBadRequestError("Duplicate role ID")
		}

		seen[role.ID] = true
	}

	return nil
}

func (s *UserServiceImpl) CreateUser(ctx context.Context, user entity.User) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: create user started", reqID)

	if errResp := validateUserRoles(user.Role); errResp != nil {
		return 0, errResp
	}

	userID, errResp := s.userRepo.CreateUser(ctx, user)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>user: create user completed & user id is "+strconv.Itoa(userID), reqID)
	return userID, nil
}

func (s *UserServiceImpl) PartialUpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: partila update user started for user id "+strconv.Itoa(user.ID), reqID)

	if errResp := validateUserRoles(user.Role); errResp != nil {
		return errResp
	}

	errResp := s.userRepo.PartialUpdateUser(ctx, user)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>user: update user completed for user id "+strconv.Itoa(user.ID), reqID)
	return nil
}

func (s *UserServiceImpl) UpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: update user started for user id "+strconv.Itoa(user.ID), reqID)

	if len(user.Role) > 0 {
		if errResp := validateUserRoles(user.Role); errResp != nil {
			return errResp
		}
	}

	errResp := s.userRepo.UpdateUser(ctx, user)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>user: update user completed for user id "+strconv.Itoa(user.ID), reqID)
	return nil
}

func (s *UserServiceImpl) DeleteUser(ctx context.Context, userID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: delete user started for user id "+strconv.Itoa(userID), reqID)

	errResp := s.userRepo.DeleteUser(ctx, userID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("core>service>user: delete user completed for user id "+strconv.Itoa(userID), reqID)
	return nil
}

func (s *UserServiceImpl) GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: get user started for user id "+strconv.Itoa(userID), reqID)

	user, errResp := s.userRepo.GetUserbyID(ctx, userID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return entity.User{}, errResp
	}

	log.Info("core>service>user: user fetched successfully for user id "+strconv.Itoa(userID), reqID)
	return user, nil
}

func (s *UserServiceImpl) ListUser(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.User, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: user list started", reqID)

	totalRecords, totalFilteredRecords, usersEntity, errResp := s.userRepo.ListUser(ctx, filter)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, 0, nil, errResp
	}

	log.Info("core>service>user: user list completed", reqID)
	return totalRecords, totalFilteredRecords, usersEntity, nil
}

func (s *UserServiceImpl) ImportUsers(ctx context.Context, users []entity.User) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>user: import users started", reqID)

	if len(users) == 0 {
		return 0, errors.ResponseBadRequestError("No users provided for import")
	}

	session, err := qmsContext.GetSessionFromContext(ctx)
	if err != nil {
		log.Error("failed to get session: "+err.Error(), reqID)
		return 0, errors.ResponseUnauthorizedError("Unauthorized")
	}

	if session.UserID <= 0 {
		return 0, errors.ResponseUnauthorizedError("Invalid user session")
	}

	for i, user := range users {
		rowNum := strconv.Itoa(i + 2)

		if strings.TrimSpace(user.FirstName) == "" {
			return 0, errors.ResponseBadRequestError("Row " + rowNum + ": First name is required")
		}

		if strings.TrimSpace(user.Email) == "" {
			return 0, errors.ResponseBadRequestError("Row " + rowNum + ": Email is required")
		}

		if len(user.PlantRoles) == 0 {
			return 0, errors.ResponseBadRequestError("Row " + rowNum + ": At least one plant-role assignment is required")
		}
	}

	successCount, errResp := s.userRepo.ImportUsers(ctx, users, session.UserID)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return 0, errResp
	}

	log.Info("core>service>user: import users completed. Count: "+strconv.Itoa(successCount), reqID)
	return successCount, nil
}
