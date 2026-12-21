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
	falconContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type BusinessUnitRepoImpl struct {
	db *sqlx.DB
}

func NewBusinessUnitRepoImpl(db *sqlx.DB) (*BusinessUnitRepoImpl, error) {
	return &BusinessUnitRepoImpl{
		db: db,
	}, nil
}

func (r *BusinessUnitRepoImpl) CreateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) (int, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit: CreateBusinessUnit started", reqID)

	query := "INSERT INTO business_units (plant_id, bu_code, bu_name, description, status) VALUES(?, ?, ?, ?, ?)"

	result, err := r.db.Exec(query, businessUnit.Plant.ID, businessUnit.BuCode, businessUnit.BuName, businessUnit.Description, businessUnit.Status)
	if err != nil {
		log.Error(err.Error(), reqID)
		if mysqlErr, ok := err.(*mysql.MySQLError); ok {
			if mysqlErr.Number == 1062 {
				return 0, errors.ResponseBadRequestError(
					fmt.Sprintf("Business Unit with name '%s' already exists", businessUnit.BuName),
				)
			}
		}
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	businessUnitID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>businessUnit: CreateBusinessUnit completed & business unit id is "+strconv.Itoa(int(businessUnitID)), reqID)
	return int(businessUnitID), nil
}

func (r *BusinessUnitRepoImpl) PartialUpdateBusinessUnit(ctx context.Context, businessUnit entity.BusinessUnit) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit:  PartialUpdateBusinessUnit started for business unit id "+strconv.FormatInt(businessUnit.ID, 10), reqID)

	columns := []string{}
	args := []interface{}{}

	if businessUnit.BuCode != "" {
		columns = append(columns, "bu_code=?")
		args = append(args, businessUnit.BuCode)
	}

	if businessUnit.BuName != "" {
		columns = append(columns, "bu_name=?")
		args = append(args, businessUnit.BuName)
	}

	if businessUnit.Description != "" {
		columns = append(columns, "description=?")
		args = append(args, businessUnit.Description)
	}

	if businessUnit.Plant.ID != 0 {
		columns = append(columns, "plant_id=?")
		args = append(args, businessUnit.Plant.ID)
	}

	if businessUnit.Status != "" {
		columns = append(columns, "status=?")
		args = append(args, businessUnit.Status)
	}

	args = append(args, businessUnit.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE business_units SET " + columnStr + " WHERE  id=?  AND business_units.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>businessUnit: PartialUpdateBusinessUnit completed for business unit id "+strconv.FormatInt(businessUnit.ID, 10), reqID)
	return nil
}

func (r *BusinessUnitRepoImpl) DeleteBusinessUnit(ctx context.Context, businessUnitID int) errors.Response {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit: DeleteBusinessUnit started for business unit id "+strconv.Itoa(businessUnitID), reqID)

	query := "UPDATE business_units SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), businessUnitID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>businessUnit: DeleteBusinessUnit completed for business unit id "+strconv.Itoa(businessUnitID), reqID)
	return nil
}

func (r *BusinessUnitRepoImpl) GetBusinessUnitbyID(ctx context.Context, businessUnitID int) (entity.BusinessUnit, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit: GetBusinessUnitbyID started for business unit id "+strconv.Itoa(businessUnitID), reqID)

	query := "SELECT * FROM business_units WHERE business_units.id=? AND business_units.deleted_at IS NULL"

	businessUnitModel := model.BusinessUnit{}
	businessUnitEntity := entity.BusinessUnit{}

	err := r.db.Get(&businessUnitModel, query, businessUnitID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return businessUnitEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	businessUnitEntity = converter.BusinessUnitModelToBusinessUnitEntity(businessUnitModel)

	log.Info("core>repo>businessUnit: GetBusinessUnitbyID completed for business unit id "+strconv.Itoa(businessUnitID), reqID)
	return businessUnitEntity, nil
}

func (r *BusinessUnitRepoImpl) ListBusinessUnit(ctx context.Context, filter *filters.ListFilter) (int, []entity.BusinessUnit, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit: ListBusinessUnit started", reqID)

	queryStatement := "SELECT * FROM business_units "

	modelmap := model.BusinessUnitModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND business_units.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  business_units.deleted_at IS NULL "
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

	businessUnitsModel := []model.BusinessUnit{}

	err = r.db.Select(&businessUnitsModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	businessUnitEntities := []entity.BusinessUnit{}

	for _, businessUnitModel := range businessUnitsModel {
		businessUnitEntity := converter.BusinessUnitModelToBusinessUnitEntity(businessUnitModel)
		businessUnitEntities = append(businessUnitEntities, businessUnitEntity)
	}

	log.Info("core>repo>businessUnit: ListBusinessUnit completed", reqID)
	return count, businessUnitEntities, nil
}

func (r *BusinessUnitRepoImpl) GetBusinessUnitDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.BusinessUnit, errors.Response) {
	reqID, _ := falconContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>businessUnit: GetBusinessUnitDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	businessUnitModel := model.BusinessUnit{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&businessUnitModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	businessUnitEntity := converter.BusinessUnitModelToBusinessUnitEntity(businessUnitModel)

	log.Info("core>repo>businessUnit: GetBusinessUnitDetails completed", reqID)
	return &businessUnitEntity, nil
}
