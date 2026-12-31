package repo

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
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

type DepartmentRepoImpl struct {
	db *sqlx.DB
}

func NewDepartmentRepoImpl(db *sqlx.DB) (*DepartmentRepoImpl, error) {
	return &DepartmentRepoImpl{
		db: db,
	}, nil
}

func (r *DepartmentRepoImpl) CreateDepartment(ctx context.Context, department entity.Department) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department: CreateDepartment started", reqID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `INSERT INTO departments (department_name, status) VALUES (?, ?)`

	result, err := tx.ExecContext(ctx, query, department.DepartmentName, department.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return 0, errors.ResponseBadRequestError(
				fmt.Sprintf("Department with name '%s' already exists", department.DepartmentName))
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	departmentID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>department: CreateDepartment completed & department id is "+strconv.Itoa(int(departmentID)), reqID)
	return int(departmentID), nil
}

func (r *DepartmentRepoImpl) PartialUpdateDepartment(ctx context.Context, department entity.Department) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department:  PartialUpdateDepartment started for department id "+strconv.Itoa(department.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if department.DepartmentName != "" {
		columns = append(columns, "department_name=?")
		args = append(args, department.DepartmentName)
	}

	if department.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, department.Status)
	}

	args = append(args, department.UUID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE departments SET " + columnStr + " WHERE  uuid=?  AND departments.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>department: PartialUpdateDepartment completed for department id "+strconv.Itoa(department.ID), reqID)
	return nil
}

func (r *DepartmentRepoImpl) DeleteDepartment(ctx context.Context, departmentID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department: DeleteDepartment started for department id "+departmentID, reqID)

	query := "UPDATE departments SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), departmentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>department: DeleteDepartment completed for department id "+departmentID, reqID)
	return nil
}

func (r *DepartmentRepoImpl) GetDepartmentbyID(ctx context.Context, departmentID string) (entity.Department, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department: GetDepartmentbyID started for department id "+departmentID, reqID)

	query := "SELECT * FROM departments WHERE departments.uuid=? AND departments.deleted_at IS NULL"

	departmentModel := model.Department{}
	departmentEntity := entity.Department{}

	err := r.db.Get(&departmentModel, query, departmentID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return departmentEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	departmentEntity = converter.DepartmentModelToDepartmentEntity(departmentModel)

	log.Info("core>repo>department: GetDepartmentbyID completed for department id "+departmentID, reqID)
	return departmentEntity, nil
}

func (r *DepartmentRepoImpl) ListDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.Department, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department: ListDepartment started", reqID)

	modelmap := model.DepartmentModelMap

	totalRecordQuery := `
        SELECT COUNT(id)
        FROM departments
        WHERE deleted_at IS NULL
    `

	var totalRecords int

	err := r.db.GetContext(ctx, &totalRecords, totalRecordQuery)
	if err != nil {
		log.Error("failed to fetch total department count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	whereString := "departments.deleted_at IS NULL"

	if len(whereStr) > 0 {
		whereString += " AND " + strings.Join(whereStr, " AND ")
	}

	filteredCountQuery := `
        SELECT COUNT(id)
        FROM departments
        WHERE ` + whereString

	var totalFilteredRecords int

	err = r.db.GetContext(ctx, &totalFilteredRecords, filteredCountQuery, args...)
	if err != nil {
		log.Error("failed to fetch filtered department count: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	queryStatement := `
        SELECT *
        FROM departments
        WHERE ` + whereString

	sortStr := filterPkg.CreateSortStr(filter.SortOption, modelmap)

	queryStatement += sortStr

	var limitQueryStmt string

	emptySortOption := filters.SortOption{}

	if filter.Page == 0 &&
		len(filter.Filters) == 0 &&
		filter.SortOption == emptySortOption {

		limitQueryStmt = queryStatement

	} else {

		if filter.Page == 0 {
			filter.Page = 1
		}

		limitQueryStmt = queryStatement + " LIMIT ?,?"
	}

	queryArgs := append([]interface{}{}, args...)

	if limitQueryStmt != queryStatement {
		offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (filter.Page - 1)
		queryArgs = append(queryArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	departmentsModel := []model.Department{}

	err = r.db.SelectContext(ctx, &departmentsModel, limitQueryStmt, queryArgs...)
	if err != nil {
		log.Error("failed to fetch departments: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	departmentEntities := []entity.Department{}

	for _, departmentModel := range departmentsModel {
		departmentEntity := converter.DepartmentModelToDepartmentEntity(departmentModel)
		departmentEntities = append(departmentEntities, departmentEntity)
	}

	log.Info("core>repo>department: ListDepartment completed", reqID)
	return totalRecords, totalFilteredRecords, departmentEntities, nil
}

func (r *DepartmentRepoImpl) GetDepartmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.Department, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>department: GetDepartmentDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	departmentModel := model.Department{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&departmentModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	departmentEntity := converter.DepartmentModelToDepartmentEntity(departmentModel)

	log.Info("core>repo>department: GetDepartmentDetails completed", reqID)
	return &departmentEntity, nil
}
