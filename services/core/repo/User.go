package repo

import (
	"context"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type UserRepoImpl struct {
	db *sqlx.DB
}

func NewUserRepoImpl(db *sqlx.DB) (*UserRepoImpl, error) {
	return &UserRepoImpl{
		db: db,
	}, nil
}

func (r *UserRepoImpl) CreateUser(ctx context.Context, user entity.User) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: CreateUser started", reqID)

	query := "INSERT INTO users (uuid, email, password, is_password_set, first_name, last_name, status, last_login_at, session_token, registered_from_url) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, user.UUID, user.Email, user.Password, user.IsPasswordSet, user.FirstName, user.LastName, user.Status, user.LastLoginAt, user.SessionToken, user.RegisteredFromUrl)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	userID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>user: CreateUser completed & user id is "+strconv.Itoa(int(userID)), reqID)
	return int(userID), nil
}

func (r *UserRepoImpl) PartialUpdateUser(ctx context.Context, user entity.User) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)

	columns := []string{}
	args := []interface{}{}

	if user.Email != "" {
		columns = append(columns, "email=?")
		args = append(args, user.Email)
	}

	if user.FirstName != "" {
		columns = append(columns, "first_name=?")
		args = append(args, user.FirstName)
	}

	if user.IsPasswordSet != "" {
		columns = append(columns, "is_password_set=?")
		args = append(args, user.IsPasswordSet)
	}

	if user.LastName != "" {
		columns = append(columns, "last_name=?")
		args = append(args, user.LastName)
	}

	if user.Password != "" {
		columns = append(columns, "password=?")
		args = append(args, user.Password)
	}

	if user.RegisteredFromUrl != "" {
		columns = append(columns, "registered_from_url=?")
		args = append(args, user.RegisteredFromUrl)
	}

	if user.SessionToken != "" {
		columns = append(columns, "session_token=?")
		args = append(args, user.SessionToken)
	}

	if user.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, user.Status)
	}

	// if user.UUID != {
	// 		columns = append(columns, "uuid=?")
	// 	    args = append(args, user.UUID)
	// 	}

	args = append(args, user.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE users SET " + columnStr + " WHERE  id=?  AND users.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	return nil
}

func (r *UserRepoImpl) GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: GetUserbyID started for user id "+strconv.Itoa(userID), reqID)

	query := "SELECT * FROM users WHERE users.id=? AND users.deleted_at IS NULL"

	userModel := model.User{}
	userEntity := entity.User{}

	err := r.db.Get(&userModel, query, userID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return userEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	userEntity = converter.UserModelToUserEntity(userModel)

	log.Info("core>repo>user: GetUserbyID completed for user id "+strconv.Itoa(userID), reqID)
	return userEntity, nil
}

func (r *UserRepoImpl) ListUser(ctx context.Context, filter *filters.ListFilter) (int, []entity.User, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: ListUser started", reqID)

	queryStatement := "SELECT * FROM users "

	modelmap := model.UserModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND users.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  users.deleted_at IS NULL "
	}

	whereString := strings.Join(whereStr, " AND ")
	whereString = "WHERE " + whereString

	queryStatement = queryStatement + whereString + nullString

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)
	queryStatement = queryStatement + sortStr

	var limitQueryStmt string

	emptySortOption := filters.SortOption{}

	totalRecordQueryStatement := "SELECT COUNT(id) as totalRecords FROM (" + queryStatement + ") as result  "
	var count int
	err := r.db.Get(&count, totalRecordQueryStatement, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if filter.Page == 0 && len(filter.Filters) == 0 && filter.SortOption == emptySortOption {
		limitQueryStmt = queryStatement

	} else if filter.Page == 0 || filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != emptySortOption {
		if filter.Page == 0 {
			filter.Page = 1
		}

		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)
		limitQueryStmt = queryStatement + " LIMIT ?,?"
		args = append(args, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	usersModel := []model.User{}

	err = r.db.Select(&usersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	userEntities := []entity.User{}

	for _, userModel := range usersModel {
		userEntity := converter.UserModelToUserEntity(userModel)
		userEntities = append(userEntities, userEntity)
	}

	log.Info("core>repo>user: ListUser completed", reqID)
	return count, userEntities, nil
}

func (r *UserRepoImpl) GetUserDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.User, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>user: GetUserDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	userModel := model.User{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&userModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	userEntity := converter.UserModelToUserEntity(userModel)

	log.Info("core>repo>user: GetUserDetails completed", reqID)
	return &userEntity, nil
}
