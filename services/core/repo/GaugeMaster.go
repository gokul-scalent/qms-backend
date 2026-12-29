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

type GaugeMasterRepoImpl struct {
	db                       *sqlx.DB
	gaugeMaintenancePlanRepo *GaugeMaintenancePlanRepoImpl
}

func NewGaugeMasterRepoImpl(db *sqlx.DB) (*GaugeMasterRepoImpl, error) {
	gaugeMaintenancePlanRepo, err := NewGaugeMaintenancePlanRepoImpl(db)
	if err != nil {
		return nil, err
	}

	return &GaugeMasterRepoImpl{
		db:                       db,
		gaugeMaintenancePlanRepo: gaugeMaintenancePlanRepo,
	}, nil
}

// toSQLDate converts an RFC3339 or YYYY-MM-DD string to YYYY-MM-DD for a MySQL DATE column.
// An empty string yields nil (stored as NULL). ok is false when the value cannot be parsed.
func toSQLDate(value string) (date interface{}, ok bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.Format("2006-01-02"), true
	}
	if t, err := time.Parse("2006-01-02", value); err == nil {
		return t.Format("2006-01-02"), true
	}
	return nil, false
}

func (r *GaugeMasterRepoImpl) CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: CreateGaugeMaster started", reqID)

	// Begin transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	// Step 1: Insert Gauge Master
	query := `INSERT INTO gauge_master (
		gauge_id, guage_desc, plant_id, bu_id, gauge_type, go_nogo,
		gauge_location, make, model, sr_no, sandards, ` + "`range`" + `, l_c,
		dept_id, payment_conditions, registration_date, gauge_status,
		remark, calibration_frequency_months, last_calibration_date,
		next_calibration_date, maintenance_required, newly_purchased,
		purchase_remark, created_by, updated_by
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := tx.ExecContext(ctx, query,
		gaugeMaster.GaugeID,
		gaugeMaster.GuageDesc,
		gaugeMaster.Plant.ID,
		gaugeMaster.BuID,
		gaugeMaster.GaugeType,
		gaugeMaster.GoNogo,
		gaugeMaster.GaugeLocation,
		gaugeMaster.Make,
		gaugeMaster.Model,
		gaugeMaster.SrNo,
		gaugeMaster.Sandards,
		gaugeMaster.Range,
		gaugeMaster.LC,
		gaugeMaster.DeptID,
		gaugeMaster.PaymentConditions,
		gaugeMaster.RegistrationDate,
		gaugeMaster.GaugeStatus,
		gaugeMaster.Remark,
		gaugeMaster.CalibrationFrequencyMonths,
		gaugeMaster.LastCalibrationDate,
		gaugeMaster.NextCalibrationDate,
		gaugeMaster.MaintenanceRequired,
		gaugeMaster.NewlyPurchased,
		gaugeMaster.PurchaseRemark,
		gaugeMaster.CreatedBy,
		gaugeMaster.UpdatedBy,
	)

	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// Retrieve newly created Gauge Master ID
	gaugeMasterID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if gaugeMaster.MaintenanceRequired == "YES" {

		// Step 2: Insert Gauge Maintenance Plan
		maintenanceQuery := `INSERT INTO gauge_maintenance_plans (
			gauge_id,
			frequency,
			by_internal,
			by_external,
			checksheet_path,
			last_maintenance_date,
			remark
		) VALUES (?, ?, ?, ?, ?, ?, ?)`

		// maintenance := gaugeMaster.GaugeMaintenancePlan

		// _, err = tx.ExecContext(ctx, maintenanceQuery,
		// 	gaugeMasterID,
		// 	maintenance.Frequency,
		// 	maintenance.ByInternal,
		// 	maintenance.ByExternal,
		// 	maintenance.ChecksheetPath,
		// 	lastMaintenanceDate,
		// 	maintenance.Remark,
		// )

		for _, plan := range gaugeMaster.GaugeMaintenancePlan {
			lastMaintenanceDate, ok := toSQLDate(plan.LastMaintenanceDate)
			if !ok {
				log.Error("core>repo>gaugeMaster: invalid lastMaintenanceDate", reqID)
				return 0, errors.ResponseBadRequestError("invalid lastMaintenanceDate")
			}
			_, err := tx.ExecContext(ctx, maintenanceQuery,
				gaugeMasterID,
				plan.Frequency,
				plan.ByInternal,
				plan.ByExternal,
				plan.ChecksheetPath,
				lastMaintenanceDate,
				plan.Remark,
			)

			if err != nil {
				log.Error(err.Error(), reqID)
				return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
			}
		}

	}

	// Step 3: Commit transaction
	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info(
		"core>repo>gaugeMaster: CreateGaugeMaster completed & gauge master id is "+strconv.Itoa(int(gaugeMasterID)),
		reqID,
	)

	return int(gaugeMasterID), nil
}

func (r *GaugeMasterRepoImpl) PartialUpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster:  PartialUpdateGaugeMaster started for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)

	columns := []string{}
	args := []interface{}{}

	if gaugeMaster.BuID != 0 {
		columns = append(columns, "bu_id=?")
		args = append(args, gaugeMaster.BuID)
	}

	if gaugeMaster.CalibrationFrequencyMonths != 0 {
		columns = append(columns, "calibration_frequency_months=?")
		args = append(args, gaugeMaster.CalibrationFrequencyMonths)
	}

	if gaugeMaster.CreatedBy != 0 {
		columns = append(columns, "created_by=?")
		args = append(args, gaugeMaster.CreatedBy)
	}

	if gaugeMaster.DeptID != 0 {
		columns = append(columns, "dept_id=?")
		args = append(args, gaugeMaster.DeptID)
	}

	if gaugeMaster.GaugeID != "" {
		columns = append(columns, "gauge_id=?")
		args = append(args, gaugeMaster.GaugeID)
	}

	if gaugeMaster.GaugeLocation != "" {
		columns = append(columns, "gauge_location=?")
		args = append(args, gaugeMaster.GaugeLocation)
	}

	if gaugeMaster.GaugeStatus != "" {
		columns = append(columns, "gauge_status=?")
		args = append(args, gaugeMaster.GaugeStatus)
	}

	if gaugeMaster.GaugeType != "" {
		columns = append(columns, "gauge_type=?")
		args = append(args, gaugeMaster.GaugeType)
	}

	if gaugeMaster.GoNogo != "" {
		columns = append(columns, "go_nogo=?")
		args = append(args, gaugeMaster.GoNogo)
	}

	if gaugeMaster.GuageDesc != "" {
		columns = append(columns, "guage_desc=?")
		args = append(args, gaugeMaster.GuageDesc)
	}

	if gaugeMaster.LC != "" {
		columns = append(columns, "l_c=?")
		args = append(args, gaugeMaster.LC)
	}

	if gaugeMaster.LastCalibrationDate.IsZero() {
		columns = append(columns, "last_calibration_date=?")
		args = append(args, gaugeMaster.LastCalibrationDate)
	}

	if gaugeMaster.MaintenanceRequired != "" {
		columns = append(columns, "maintenance_required=?")
		args = append(args, gaugeMaster.MaintenanceRequired)
	}

	if gaugeMaster.Make != "" {
		columns = append(columns, "make=?")
		args = append(args, gaugeMaster.Make)
	}

	if gaugeMaster.Model != "" {
		columns = append(columns, "model=?")
		args = append(args, gaugeMaster.Model)
	}

	if gaugeMaster.NewlyPurchased != "" {
		columns = append(columns, "newly_purchased=?")
		args = append(args, gaugeMaster.NewlyPurchased)
	}

	if !gaugeMaster.NextCalibrationDate.IsZero() {
		columns = append(columns, "next_calibration_date=?")
		args = append(args, gaugeMaster.NextCalibrationDate)
	}

	if gaugeMaster.PaymentConditions != "" {
		columns = append(columns, "payment_conditions=?")
		args = append(args, gaugeMaster.PaymentConditions)
	}

	if gaugeMaster.Plant.ID != 0 {
		columns = append(columns, "plant_id=?")
		args = append(args, gaugeMaster.ID)
	}

	if gaugeMaster.PurchaseRemark != "" {
		columns = append(columns, "purchase_remark=?")
		args = append(args, gaugeMaster.PurchaseRemark)
	}

	if gaugeMaster.Range != "" {
		columns = append(columns, "range=?")
		args = append(args, gaugeMaster.Range)
	}

	if !gaugeMaster.RegistrationDate.IsZero() {
		columns = append(columns, "registration_date=?")
		args = append(args, gaugeMaster.RegistrationDate)
	}

	if gaugeMaster.Remark != "" {
		columns = append(columns, "remark=?")
		args = append(args, gaugeMaster.Remark)
	}

	if gaugeMaster.Sandards != "" {
		columns = append(columns, "sandards=?")
		args = append(args, gaugeMaster.Sandards)
	}

	if gaugeMaster.SrNo != "" {
		columns = append(columns, "sr_no=?")
		args = append(args, gaugeMaster.SrNo)
	}

	if gaugeMaster.UUID != "" {
		columns = append(columns, "uuid=?")
		args = append(args, gaugeMaster.UUID)
	}

	if gaugeMaster.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, gaugeMaster.UpdatedBy)
	}

	args = append(args, gaugeMaster.ID)

	columnStr := strings.Join(columns, ", ")

	if columnStr != "" {
		query := "UPDATE gauge_master SET " + columnStr + " WHERE  id=?  AND gauge_master.deleted_at IS NULL"

		_, err := r.db.Exec(query, args...)
		if err != nil {
			log.Error(err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>gaugeMaster: PartialUpdateGaugeMaster completed for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)
	return nil
}

func (r *GaugeMasterRepoImpl) UpdateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: UpdateGaugeMaster started for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)

	query := "UPDATE gauge_master SET uuid=?, gauge_id=?, guage_desc=?, plant_id=?, bu_id=?, gauge_type=?, go_nogo=?, gauge_location=?, make=?, model=?, sr_no=?, sandards=?, range=?, l_c=?, dept_id=?, payment_conditions=?, registration_date=?, gauge_status=?, remark=?, calibration_frequency_months=?, last_calibration_date=?, next_calibration_date=?, maintenance_required=?, newly_purchased=?, purchase_remark=?, created_by=?, updated_by=? WHERE id=?  	AND deleted_at IS NULL"

	_, err := r.db.Exec(query, gaugeMaster.UUID, gaugeMaster.GaugeID, gaugeMaster.GuageDesc, gaugeMaster.ID, gaugeMaster.BuID, gaugeMaster.GaugeType, gaugeMaster.GoNogo, gaugeMaster.GaugeLocation, gaugeMaster.Make, gaugeMaster.Model, gaugeMaster.SrNo, gaugeMaster.Sandards, gaugeMaster.Range, gaugeMaster.LC, gaugeMaster.DeptID, gaugeMaster.PaymentConditions, gaugeMaster.RegistrationDate, gaugeMaster.GaugeStatus, gaugeMaster.Remark, gaugeMaster.CalibrationFrequencyMonths, gaugeMaster.LastCalibrationDate, gaugeMaster.NextCalibrationDate, gaugeMaster.MaintenanceRequired, gaugeMaster.NewlyPurchased, gaugeMaster.PurchaseRemark, gaugeMaster.CreatedBy, gaugeMaster.UpdatedBy, gaugeMaster.ID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>gaugeMaster: UpdateGaugeMaster completed for gauge master id "+strconv.Itoa(gaugeMaster.ID), reqID)
	return nil
}

func (r *GaugeMasterRepoImpl) DeleteGaugeMaster(ctx context.Context, gaugeMasterUUID string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: DeleteGaugeMaster started for gauge master id "+gaugeMasterUUID, reqID)

	gaugeMaster, errResp := r.GetGaugeMasterbyUUID(ctx, gaugeMasterUUID)
	if errResp != nil {
		return errResp
	}

	for _, plan := range gaugeMaster.GaugeMaintenancePlan {
		if errResp := r.gaugeMaintenancePlanRepo.DeleteGaugeMaintenancePlan(ctx, plan.ID); errResp != nil {
			log.Error(errResp.Error(), reqID)
			return errResp
		}
	}

	query := "UPDATE gauge_master SET deleted_at = ? WHERE uuid = ?"

	_, err := r.db.Exec(query, time.Now(), gaugeMasterUUID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>gaugeMaster: DeleteGaugeMaster completed for gauge master id "+gaugeMasterUUID, reqID)
	return nil
}

func (r *GaugeMasterRepoImpl) GetGaugeMasterbyUUID(ctx context.Context, gaugeMasterUUID string) (entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: GetGaugeMasterbyUUID started for gauge master id "+gaugeMasterUUID, reqID)

	query := "SELECT * FROM gauge_master WHERE gauge_master.uuid=? AND gauge_master.deleted_at IS NULL"

	gaugeMasterModel := model.GaugeMaster{}
	gaugeMasterEntity := entity.GaugeMaster{}

	err := r.db.Get(&gaugeMasterModel, query, gaugeMasterUUID)
	if err != nil {
		log.Error(err.Error(), reqID)
		return gaugeMasterEntity, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	gaugeMasterEntity = converter.GaugeMasterModelToGaugeMasterEntity(gaugeMasterModel)
	maintenancePlans, errResp := r.getGaugeMaintenancePlans(ctx, gaugeMasterEntity.ID)
	if errResp != nil {
		return gaugeMasterEntity, errResp
	}
	gaugeMasterEntity.GaugeMaintenancePlan = maintenancePlans

	log.Info("core>repo>gaugeMaster: GetGaugeMasterbyID completed for gauge master id "+gaugeMasterUUID, reqID)
	return gaugeMasterEntity, nil
}

func (r *GaugeMasterRepoImpl) ListGaugeMaster(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: ListGaugeMaster started", reqID)

	queryStatement := "SELECT * FROM gauge_master "

	modelmap := model.GaugeMasterModelMap

	whereStr, args := filterPkg.CreateFilterStr(filter.Filters, modelmap)

	nullString := " AND gauge_master.deleted_at IS NULL "

	if len(whereStr) == 0 {
		nullString = "  gauge_master.deleted_at IS NULL "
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

	gaugeMastersModel := []model.GaugeMaster{}

	err = r.db.Select(&gaugeMastersModel, limitQueryStmt, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	gaugeMasterEntities := []entity.GaugeMaster{}

	for _, gaugeMasterModel := range gaugeMastersModel {
		gaugeMasterEntity := converter.GaugeMasterModelToGaugeMasterEntity(gaugeMasterModel)
		maintenancePlans, errResp := r.getGaugeMaintenancePlans(ctx, gaugeMasterEntity.ID)
		if errResp != nil {
			return 0, nil, errResp
		}
		gaugeMasterEntity.GaugeMaintenancePlan = maintenancePlans
		gaugeMasterEntities = append(gaugeMasterEntities, gaugeMasterEntity)
	}

	log.Info("core>repo>gaugeMaster: ListGaugeMaster completed", reqID)
	return count, gaugeMasterEntities, nil
}
func (r *GaugeMasterRepoImpl) GetGaugeMasterDetails(ctx context.Context, selectColumns []string, table string, whereColumn []string, args []interface{}) (*entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: GetGaugeMasterDetails started", reqID)

	selectStr := strings.Join(selectColumns, ", ")
	whereStr := strings.Join(whereColumn, " AND ")

	gaugeMasterModel := model.GaugeMaster{}

	query := "SELECT " + selectStr + " FROM " + table + " WHERE " + whereStr
	err := r.db.Get(&gaugeMasterModel, query, args...)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	gaugeMasterEntity := converter.GaugeMasterModelToGaugeMasterEntity(gaugeMasterModel)
	maintenancePlans, errResp := r.getGaugeMaintenancePlans(ctx, gaugeMasterEntity.ID)
	if errResp != nil {
		return nil, errResp
	}
	gaugeMasterEntity.GaugeMaintenancePlan = maintenancePlans

	log.Info("core>repo>gaugeMaster: GetGaugeMasterDetails completed", reqID)
	return &gaugeMasterEntity, nil
}

func (r *GaugeMasterRepoImpl) getGaugeMaintenancePlans(ctx context.Context, gaugeMasterID int) ([]entity.GaugeMaintenancePlan, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	query := `SELECT * FROM gauge_maintenance_plans
		WHERE gauge_id = ? AND deleted_at IS NULL
		ORDER BY id ASC`

	maintenancePlanModels := []model.GaugeMaintenancePlan{}
	if err := r.db.SelectContext(ctx, &maintenancePlanModels, query, gaugeMasterID); err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	maintenancePlans := make([]entity.GaugeMaintenancePlan, 0, len(maintenancePlanModels))
	for _, maintenancePlanModel := range maintenancePlanModels {
		maintenancePlans = append(maintenancePlans, converter.GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(maintenancePlanModel))
	}

	return maintenancePlans, nil
}
