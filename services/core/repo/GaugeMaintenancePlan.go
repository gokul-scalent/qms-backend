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

type GaugeMaintenancePlanRepoImpl struct {
	db *sqlx.DB
}

func NewGaugeMaintenancePlanRepoImpl(db *sqlx.DB) (*GaugeMaintenancePlanRepoImpl, error) {
	return &GaugeMaintenancePlanRepoImpl{
		db: db,
	}, nil
}

func (r *GaugeMaintenancePlanRepoImpl) CreateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: CreateGaugeMaintenancePlan started", reqID)

	query := "INSERT INTO gauge_maintenance_plans (uuid, gauge_id, frequency, by_internal, by_external, checksheet_path, remark, last_maintenance_date, created_by) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)"

	lastMaintenanceDate, ok := toSQLDate(gaugeMaintenancePlan.LastMaintenanceDate)
	if !ok {
		log.Error("core>repo>gaugeMaintenancePlan: invalid lastMaintenanceDate", reqID)
		return 0, errors.ResponseBadRequestError("invalid lastMaintenanceDate")
	}

	result, err := r.db.Exec(query, gaugeMaintenancePlan.UUID, gaugeMaintenancePlan.GaugeID, gaugeMaintenancePlan.Frequency, gaugeMaintenancePlan.ByInternal, gaugeMaintenancePlan.ByExternal, gaugeMaintenancePlan.ChecksheetPath, gaugeMaintenancePlan.Remark, lastMaintenanceDate, gaugeMaintenancePlan.CreatedBy)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	gaugeMaintenancePlanID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>gaugeMaintenancePlan: CreateGaugeMaintenancePlan completed & gauge maintenance plan id is "+strconv.Itoa(int(gaugeMaintenancePlanID)), reqID)
	return int(gaugeMaintenancePlanID), nil
}

func (r *GaugeMaintenancePlanRepoImpl) PartialUpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan:  PartialUpdateGaugeMaintenancePlan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if gaugeMaintenancePlan.ByExternal != 0 {
		columns = append(columns, "by_external=?")
		args = append(args, gaugeMaintenancePlan.ByExternal)
	}

	if gaugeMaintenancePlan.ByInternal != 0 {
		columns = append(columns, "by_internal=?")
		args = append(args, gaugeMaintenancePlan.ByInternal)
	}

	if gaugeMaintenancePlan.ChecksheetPath != "" {
		columns = append(columns, "checksheet_path=?")
		args = append(args, gaugeMaintenancePlan.ChecksheetPath)
	}

	if gaugeMaintenancePlan.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, gaugeMaintenancePlan.CreatedBy)
	}

	if gaugeMaintenancePlan.Frequency != "" {
		columns = append(columns, "frequency=?")
		args = append(args, gaugeMaintenancePlan.Frequency)
	}

	if gaugeMaintenancePlan.GaugeID != 0 {
		columns = append(columns, "gauge_id=?")
		args = append(args, gaugeMaintenancePlan.GaugeID)
	}

	// if gaugeMaintenancePlan.LastMaintenanceDate {
	// 	columns = append(columns, "last_maintenance_date=?")
	// 	args = append(args, gaugeMaintenancePlan.LastMaintenanceDate)
	// }

	if gaugeMaintenancePlan.Remark != "" {
		columns = append(columns, "remark=?")
		args = append(args, gaugeMaintenancePlan.Remark)
	}

	// if gaugeMaintenancePlan.UUID != {
	// 		columns = append(columns, "uuid=?")
	// 	    args = append(args, gaugeMaintenancePlan.UUID)
	// 	}

	args = append(args, gaugeMaintenancePlan.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE gauge_maintenance_plans SET " + columnStr + " WHERE  id=?  AND gauge_maintenance_plans.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>gaugeMaintenancePlan: PartialUpdateGaugeMaintenancePlan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)
	return nil
}

func (r *GaugeMaintenancePlanRepoImpl) UpdateGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlan entity.GaugeMaintenancePlan) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: UpdateGaugeMaintenancePlan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)

	query := "UPDATE gauge_maintenance_plans SET uuid=?, gauge_id=?, frequency=?, by_internal=?, by_external=?, checksheet_path=?, remark=?, last_maintenance_date=?, created_by=? WHERE id=?  	AND deleted_at IS NULL"

	lastMaintenanceDate, ok := toSQLDate(gaugeMaintenancePlan.LastMaintenanceDate)
	if !ok {
		log.Error("core>repo>gaugeMaintenancePlan: invalid lastMaintenanceDate", reqID)
		return errors.ResponseBadRequestError("invalid lastMaintenanceDate")
	}

	_, err := r.db.Exec(query, gaugeMaintenancePlan.UUID, gaugeMaintenancePlan.GaugeID, gaugeMaintenancePlan.Frequency, gaugeMaintenancePlan.ByInternal, gaugeMaintenancePlan.ByExternal, gaugeMaintenancePlan.ChecksheetPath, gaugeMaintenancePlan.Remark, lastMaintenanceDate, gaugeMaintenancePlan.CreatedBy, gaugeMaintenancePlan.ID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>gaugeMaintenancePlan: UpdateGaugeMaintenancePlan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlan.ID), reqID)
	return nil
}

func (r *GaugeMaintenancePlanRepoImpl) DeleteGaugeMaintenancePlan(ctx context.Context, gaugeMaintenancePlanID int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: DeleteGaugeMaintenancePlan started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)

	query := "UPDATE gauge_maintenance_plans SET deleted_at = ? WHERE id = ?"

	_, err := r.db.Exec(query, time.Now(), gaugeMaintenancePlanID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>gaugeMaintenancePlan: DeleteGaugeMaintenancePlan completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	return nil
}

func (r *GaugeMaintenancePlanRepoImpl) GetGaugeMaintenancePlanbyID(ctx context.Context, gaugeMaintenancePlanID int) (entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: GetGaugeMaintenancePlanbyID started for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)

	query := "SELECT * FROM gauge_maintenance_plans WHERE gauge_maintenance_plans.id=? AND gauge_maintenance_plans.deleted_at IS NULL"

	gaugeMaintenancePlanModel := model.GaugeMaintenancePlan{}
	gaugeMaintenancePlanEntity := entity.GaugeMaintenancePlan{}

	err := r.db.Get(&gaugeMaintenancePlanModel, query, gaugeMaintenancePlanID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return gaugeMaintenancePlanEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	gaugeMaintenancePlanEntity = converter.GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(gaugeMaintenancePlanModel)

	log.Info("core>repo>gaugeMaintenancePlan: GetGaugeMaintenancePlanbyID completed for gauge maintenance plan id "+strconv.Itoa(gaugeMaintenancePlanID), reqID)
	return gaugeMaintenancePlanEntity, nil
}

func (r *GaugeMaintenancePlanRepoImpl) ListGaugeMaintenancePlan(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: ListGaugeMaintenancePlan started", reqID)

	queryStatement := "SELECT * FROM gauge_maintenance_plans "

	modelmap := model.GaugeMaintenancePlanModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND gauge_maintenance_plans.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  gauge_maintenance_plans.deleted_at IS NULL "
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

	gaugeMaintenancePlansModel := []model.GaugeMaintenancePlan{}

	err = r.db.Select(&gaugeMaintenancePlansModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	gaugeMaintenancePlanEntities := []entity.GaugeMaintenancePlan{}

	for _, gaugeMaintenancePlanModel := range gaugeMaintenancePlansModel {
		gaugeMaintenancePlanEntity := converter.GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(gaugeMaintenancePlanModel)
		gaugeMaintenancePlanEntities = append(gaugeMaintenancePlanEntities, gaugeMaintenancePlanEntity)
	}

	log.Info("core>repo>gaugeMaintenancePlan: ListGaugeMaintenancePlan completed", reqID)
	return count, gaugeMaintenancePlanEntities, nil
}

func (r *GaugeMaintenancePlanRepoImpl) GetGaugeMaintenancePlanDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaintenancePlan: GetGaugeMaintenancePlanDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	gaugeMaintenancePlanModel := model.GaugeMaintenancePlan{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&gaugeMaintenancePlanModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	gaugeMaintenancePlanEntity := converter.GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(gaugeMaintenancePlanModel)

	log.Info("core>repo>gaugeMaintenancePlan: GetGaugeMaintenancePlanDetails completed", reqID)
	return &gaugeMaintenancePlanEntity, nil
}
