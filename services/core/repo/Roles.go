package repo

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/scalent.io/qms-backend/entity"
	commonConstants "github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type RolesRepoImpl struct {
	db *sqlx.DB
}

func NewRolesRepoImpl(db *sqlx.DB) (*RolesRepoImpl, error) {
	return &RolesRepoImpl{
		db: db,
	}, nil
}

func (r *RolesRepoImpl) CreateRole(ctx context.Context, role entity.Role) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role: CreateRole started", reqID)

	query := "INSERT INTO roles (name, code, status) VALUES(?, ?, ?)"

	result, err := r.db.Exec(query, role.Name, role.Code, role.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	roleID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>role: CreateRole completed & role id is "+strconv.Itoa(int(roleID)), reqID)
	return int(roleID), nil
}

func (r *RolesRepoImpl) PartialUpdateRole(ctx context.Context, role entity.Role) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role:  PartialUpdateRole started for role id "+strconv.Itoa(role.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if role.Code != "" {
		columns = append(columns, "code=?")
		args = append(args, role.Code)
	}

	if role.Name != "" {
		columns = append(columns, "name=?")
		args = append(args, role.Name)
	}

	if role.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, role.Status)
	}

	args = append(args, role.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE roles SET " + columnStr + " WHERE  id=?  AND roles.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>role: PartialUpdateRole completed for role id "+strconv.Itoa(role.ID), reqID)
	return nil
}

func (r *RolesRepoImpl) DeleteRole(ctx context.Context, roleID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role: DeleteRole started for role id "+strconv.Itoa(roleID), reqID)

	query := "UPDATE roles SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), roleID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>role: DeleteRole completed for role id "+strconv.Itoa(roleID), reqID)
	return nil
}

func (r *RolesRepoImpl) GetRolebyID(ctx context.Context, roleID int) (entity.Role, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role: GetRolebyID started for role id "+strconv.Itoa(roleID), reqID)

	query := "SELECT * FROM roles WHERE roles.id=? AND roles.deleted_at IS NULL"

	roleModel := model.Role{}
	roleEntity := entity.Role{}

	err := r.db.Get(&roleModel, query, roleID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return roleEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	roleEntity = converter.RoleModelToRoleEntity(roleModel)

	log.Info("core>repo>role: GetRolebyID completed for role id "+strconv.Itoa(roleID), reqID)
	return roleEntity, nil
}

func (r *RolesRepoImpl) ListRole(ctx context.Context, filter *filters.ListFilter) (int, []entity.Role, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role: ListRole started", reqID)

	queryStatement := "SELECT * FROM roles "

	modelmap := model.RoleModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND roles.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  roles.deleted_at IS NULL "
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

	rolesModel := []model.Role{}

	err = r.db.Select(&rolesModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	roleEntities := []entity.Role{}

	for _, roleModel := range rolesModel {
		roleEntity := converter.RoleModelToRoleEntity(roleModel)
		roleEntities = append(roleEntities, roleEntity)
	}

	log.Info("core>repo>role: ListRole completed", reqID)
	return count, roleEntities, nil
}

func (r *RolesRepoImpl) GetRoleDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Role, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>role: GetRoleDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	roleModel := model.Role{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&roleModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	roleEntity := converter.RoleModelToRoleEntity(roleModel)

	log.Info("core>repo>role: GetRoleDetails completed", reqID)
	return &roleEntity, nil
}
