package repo

import (
	"context"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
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

const budSelect = `
	SELECT
		business_unit_departments.*,
		COALESCE(plants.uuid, '') AS plant_uuid,
		COALESCE(plants.plant_name, '') AS plant_name,
		COALESCE(plants.address_line_1, '') AS plant_address,
		COALESCE(plants.status, '') AS plant_status,
		COALESCE(business_units.uuid, '') AS bu_uuid,
		COALESCE(business_units.code, '') AS bu_code,
		COALESCE(business_units.name, '') AS bu_name,
		COALESCE(business_units.status, '') AS bu_status,
		COALESCE(departments.uuid, '') AS department_uuid,
		COALESCE(departments.department_name, '') AS department_name,
		COALESCE(departments.status, '') AS department_status
`

const budFrom = `
	FROM business_unit_departments
	LEFT JOIN plants ON plants.id = business_unit_departments.plant_id
	LEFT JOIN business_units ON business_units.id = business_unit_departments.bu_id
	LEFT JOIN departments ON departments.id = business_unit_departments.department_id
`

type BusinessUnitDepartmentRepoImpl struct {
	readDB *sqlx.DB
}

func NewBusinessUnitDepartmentRepoImpl(readDB *sqlx.DB) (*BusinessUnitDepartmentRepoImpl, error) {
	return &BusinessUnitDepartmentRepoImpl{
		readDB: readDB,
	}, nil
}

func budMapWriteError(err error) errors.Response {
	if mysqlErr, ok := err.(*mysql.MySQLError); ok {
		if mysqlErr.Number == 1062 {
			return errors.ResponseBadRequestError("Business unit department already exists")
		}
		if mysqlErr.Number == 1048 {
			return errors.ResponseBadRequestError("invalid plant, business unit or department")
		}
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}

func (r *BusinessUnitDepartmentRepoImpl) CreateBusinessUnitDepartment(ctx context.Context, bud entity.BusinessUnitDepartment) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: CreateBusinessUnitDepartment started", reqID)

	tx, err := r.readDB.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	query := `INSERT INTO business_unit_departments (plant_id, bu_id, department_id)
		VALUES (
			(SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL),
			(SELECT id FROM business_units WHERE uuid = ? AND deleted_at IS NULL),
			(SELECT id FROM departments WHERE uuid = ? AND deleted_at IS NULL)
		)`

	result, err := tx.ExecContext(ctx, query, bud.Plant.UUID, bud.Bu.UUID, bud.Department.UUID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, budMapWriteError(err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>businessUnitDepartment: CreateBusinessUnitDepartment completed", reqID)
	return int(id), nil
}

func (r *BusinessUnitDepartmentRepoImpl) PartialUpdateBusinessUnitDepartment(ctx context.Context, bud entity.BusinessUnitDepartment) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: PartialUpdateBusinessUnitDepartment started for "+bud.UUID, reqID)

	columns := []string{}
	args := []interface{}{}

	if bud.Plant.UUID != "" {
		columns = append(columns, "plant_id=(SELECT id FROM plants WHERE uuid=? AND deleted_at IS NULL)")
		args = append(args, bud.Plant.UUID)
	}

	if bud.Bu.UUID != "" {
		columns = append(columns, "bu_id=(SELECT id FROM business_units WHERE uuid=? AND deleted_at IS NULL)")
		args = append(args, bud.Bu.UUID)
	}

	if bud.Department.UUID != "" {
		columns = append(columns, "department_id=(SELECT id FROM departments WHERE uuid=? AND deleted_at IS NULL)")
		args = append(args, bud.Department.UUID)
	}

	if len(columns) > 0 {
		args = append(args, bud.UUID)
		query := "UPDATE business_unit_departments SET " + strings.Join(columns, ", ") + " WHERE uuid=? AND deleted_at IS NULL"

		if _, err := r.readDB.ExecContext(ctx, query, args...); err != nil {
			log.Error(err.Error(), reqID)
			return budMapWriteError(err)
		}
	}

	log.Info("core>repo>businessUnitDepartment: PartialUpdateBusinessUnitDepartment completed for "+bud.UUID, reqID)
	return nil
}

func (r *BusinessUnitDepartmentRepoImpl) UpdateBusinessUnitDepartment(ctx context.Context, bud entity.BusinessUnitDepartment) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: UpdateBusinessUnitDepartment started for "+bud.UUID, reqID)

	query := `UPDATE business_unit_departments SET
			plant_id=(SELECT id FROM plants WHERE uuid=? AND deleted_at IS NULL),
			bu_id=(SELECT id FROM business_units WHERE uuid=? AND deleted_at IS NULL),
			department_id=(SELECT id FROM departments WHERE uuid=? AND deleted_at IS NULL)
		WHERE uuid=? AND deleted_at IS NULL`

	if _, err := r.readDB.ExecContext(ctx, query, bud.Plant.UUID, bud.Bu.UUID, bud.Department.UUID, bud.UUID); err != nil {
		log.Error(err.Error(), reqID)
		return budMapWriteError(err)
	}

	log.Info("core>repo>businessUnitDepartment: UpdateBusinessUnitDepartment completed for "+bud.UUID, reqID)
	return nil
}

func (r *BusinessUnitDepartmentRepoImpl) DeleteBusinessUnitDepartment(ctx context.Context, budUUID string) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: DeleteBusinessUnitDepartment started for "+budUUID, reqID)

	query := "UPDATE business_unit_departments SET deleted_at = ? WHERE uuid = ? AND deleted_at IS NULL"

	res, err := r.readDB.ExecContext(ctx, query, time.Now(), budUUID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if affected == 0 {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>businessUnitDepartment: DeleteBusinessUnitDepartment completed for "+budUUID, reqID)
	return nil
}

func (r *BusinessUnitDepartmentRepoImpl) GetBusinessUnitDepartmentbyID(ctx context.Context, budUUID string) (entity.BusinessUnitDepartment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: GetBusinessUnitDepartmentbyID started for "+budUUID, reqID)

	query := budSelect + budFrom + " WHERE business_unit_departments.uuid = ? AND business_unit_departments.deleted_at IS NULL"

	m := model.BusinessUnitDepartment{}
	if err := r.readDB.GetContext(ctx, &m, query, budUUID); err != nil {
		log.Error(err.Error(), reqID)
		return entity.BusinessUnitDepartment{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>businessUnitDepartment: GetBusinessUnitDepartmentbyID completed for "+budUUID, reqID)
	return converter.BusinessUnitDepartmentModelToBusinessUnitDepartmentEntity(m), nil
}

func (r *BusinessUnitDepartmentRepoImpl) ListBusinessUnitDepartment(ctx context.Context, filter *filters.ListFilter) (int, int, []entity.BusinessUnitDepartment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: ListBusinessUnitDepartment started", reqID)

	var totalRecords int
	if err := r.readDB.GetContext(ctx, &totalRecords, "SELECT COUNT(id) FROM business_unit_departments WHERE deleted_at IS NULL"); err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, model.BusinessUnitDepartmentModelMap)

	conditions := []string{"business_unit_departments.deleted_at IS NULL"}
	for _, clause := range whereStr {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}
	whereString := " WHERE " + strings.Join(conditions, " AND ")

	var totalFilteredRecords int
	if err := r.readDB.GetContext(ctx, &totalFilteredRecords, "SELECT COUNT(business_unit_departments.id) "+budFrom+whereString, args...); err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	query := budSelect + budFrom + whereString + filterPkg.CreateSortStr(filter.SortOption, model.BusinessUnitDepartmentModelMap)
	queryArgs := append([]interface{}{}, args...)

	if filter.Page != 0 || len(filter.Filters) > 0 || filter.SortOption != (filters.SortOption{}) {
		page := filter.Page
		if page < 1 {
			page = 1
		}
		query += " LIMIT ?,?"
		queryArgs = append(queryArgs, commonConstants.NO_OF_RECORDS_PER_PAGE*(page-1), commonConstants.NO_OF_RECORDS_PER_PAGE)
	}

	models := []model.BusinessUnitDepartment{}
	if err := r.readDB.SelectContext(ctx, &models, query, queryArgs...); err != nil {
		log.Error(err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	entities := make([]entity.BusinessUnitDepartment, 0, len(models))
	for _, m := range models {
		entities = append(entities, converter.BusinessUnitDepartmentModelToBusinessUnitDepartmentEntity(m))
	}

	log.Info("core>repo>businessUnitDepartment: ListBusinessUnitDepartment completed", reqID)
	return totalRecords, totalFilteredRecords, entities, nil
}

func (r *BusinessUnitDepartmentRepoImpl) GetBusinessUnitDepartmentDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.BusinessUnitDepartment, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnitDepartment: GetBusinessUnitDepartmentDetails started", reqID)

	m := model.BusinessUnitDepartment{}
	query := "SELECT " + strings.Join(selectColumns, ", ") + " FROM " + table + " WHERE " + strings.Join(whereColumn, " AND ")

	if err := r.readDB.GetContext(ctx, &m, query, args...); err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	e := converter.BusinessUnitDepartmentModelToBusinessUnitDepartmentEntity(m)

	log.Info("core>repo>businessUnitDepartment: GetBusinessUnitDepartmentDetails completed", reqID)
	return &e, nil
}
