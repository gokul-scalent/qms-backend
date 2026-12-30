package repo

import (
	"context"
	"fmt"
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

// gaugeDescriptionInitial returns the short code used in a generated gauge ID.
// Known gauge descriptions use fixed industry abbreviations; unknown descriptions
// fall back to uppercase initials.
func gaugeDescriptionInitial(description string) string {
	normalized := strings.ToLower(strings.TrimSpace(description))

	switch {
	case strings.Contains(normalized, "vernier") || strings.Contains(normalized, "caliper"):
		return "VC"
	case strings.Contains(normalized, "thread plug") || strings.Contains(normalized, "plug gauge"):
		return "TPG"
	case strings.Contains(normalized, "rockwell") || strings.Contains(normalized, "hardness"):
		return "RHT"
	}

	words := strings.Fields(normalized)
	initials := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.Trim(word, "-_/.,()")
		if word == "" || word == "gauge" || word == "tester" || word == "instrument" {
			continue
		}
		initials = append(initials, strings.ToUpper(word[:1]))
	}

	initial := strings.Join(initials, "")
	if initial == "" {
		return "GA"
	}
	return initial
}

func sanitizeGaugeIDPart(value string) string {
	parts := strings.Split(strings.TrimSpace(value), "/")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, "-")
}

// generateGaugeID creates R/Gauge/<Plant>/<BU>/<DescriptionInitial>/<Serial>.
// The serial is the next available number across all gauges in that plant and BU.
func generateGaugeID(ctx context.Context, tx *sqlx.Tx, gaugeMaster *entity.GaugeMaster) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)

	var plantName string
	if err := tx.GetContext(ctx, &plantName,
		"SELECT plant_name FROM plants WHERE id = ? AND deleted_at IS NULL",
		gaugeMaster.Plant.ID); err != nil {
		log.Error("core>repo>gaugeMaster: invalid plant ID: "+err.Error(), reqID)
		return "", errors.ResponseBadRequestError("invalid plantID")
	}

	var bu struct {
		Code string `db:"code"`
		Name string `db:"name"`
	}
	if err := tx.GetContext(ctx, &bu,
		"SELECT code, name FROM business_units WHERE id = ? AND plant_id = ? AND deleted_at IS NULL",
		gaugeMaster.BuID, gaugeMaster.Plant.ID); err != nil {
		log.Error("core>repo>gaugeMaster: invalid BU ID: "+err.Error(), reqID)
		return "", errors.ResponseBadRequestError("invalid buID for selected plant")
	}

	plantName = gaugeIDFirstWord(plantName)
	buCode := gaugeBUCode(bu.Code, bu.Name)
	initial := gaugeDescriptionInitial(gaugeMaster.GuageDesc)
	plantBUPrefix := fmt.Sprintf("R/Gauge/%s/%s/", plantName, buCode)
	prefix := plantBUPrefix + initial + "/"

	var gaugeIDs []string
	if err := tx.SelectContext(ctx, &gaugeIDs,
		`SELECT gauge_id FROM gauge_master
		 WHERE plant_id = ? AND bu_id = ? AND deleted_at IS NULL
		 FOR UPDATE`,
		gaugeMaster.Plant.ID, gaugeMaster.BuID); err != nil {
		log.Error("core>repo>gaugeMaster: failed to allocate gauge ID: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError("failed to allocate gauge ID")
	}

	maxSerial := 0
	for _, gaugeID := range gaugeIDs {
		gaugeID = strings.TrimSpace(gaugeID)
		if !strings.HasPrefix(gaugeID, plantBUPrefix) {
			continue
		}
		serialPart := gaugeID[strings.LastIndex(gaugeID, "/")+1:]
		serial, err := strconv.Atoi(serialPart)
		if err == nil && serial > maxSerial {
			maxSerial = serial
		}
	}

	gaugeMaster.GaugeID = fmt.Sprintf("%s%03d", prefix, maxSerial+1)
	return gaugeMaster.GaugeID, nil
}

func (r *GaugeMasterRepoImpl) CreateGaugeMaster(ctx context.Context, gaugeMaster entity.GaugeMaster) (int, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gaugeMaster: CreateGaugeMaster started", reqID)

	// Begin transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("failed to start gauge master registration")
	}
	defer tx.Rollback()

	if _, errResp := generateGaugeID(ctx, tx, &gaugeMaster); errResp != nil {
		return 0, errResp
	}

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
		return 0, errors.ResponseInternalServerError("failed to create gauge master")
	}

	// Retrieve newly created Gauge Master ID
	gaugeMasterID, err := result.LastInsertId()
	if err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("failed to retrieve created gauge master")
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
				return 0, errors.ResponseInternalServerError("failed to create gauge maintenance plan")
			}
		}
	}

	// Step 3: Commit transaction
	if err := tx.Commit(); err != nil {
		log.Error(err.Error(), reqID)
		return 0, errors.ResponseInternalServerError("failed to complete gauge master registration")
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

	if gaugeMaster.DeptID != 0 {
		columns = append(columns, "dept_id=?")
		args = append(args, gaugeMaster.DeptID)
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

	if !gaugeMaster.LastCalibrationDate.IsZero() {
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
		args = append(args, gaugeMaster.Plant.ID)
	}

	if gaugeMaster.PurchaseRemark != "" {
		columns = append(columns, "purchase_remark=?")
		args = append(args, gaugeMaster.PurchaseRemark)
	}

	if gaugeMaster.Range != "" {
		columns = append(columns, "`range`=?")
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

	if gaugeMaster.UpdatedBy != 0 {
		columns = append(columns, "updated_by=?")
		args = append(args, gaugeMaster.UpdatedBy)
	}

	args = append(args, gaugeMaster.UUID)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>gaugeMaster: failed to start partial update transaction: "+err.Error(), reqID)
		return errors.ResponseInternalServerError("failed to start gauge master update")
	}
	defer tx.Rollback()
	log.Info("============================>>>>>"+gaugeMaster.MaintenanceRequired, "")
	maintenanceRequired := strings.EqualFold(strings.TrimSpace(gaugeMaster.MaintenanceRequired), "YES")
	maintenanceNotRequired := strings.EqualFold(strings.TrimSpace(gaugeMaster.MaintenanceRequired), "NO")
	var gaugeMasterID int
	if maintenanceRequired || maintenanceNotRequired {
		if err := tx.GetContext(ctx, &gaugeMasterID,
			"SELECT id FROM gauge_master WHERE uuid = ? AND deleted_at IS NULL FOR UPDATE",
			gaugeMaster.UUID); err != nil {
			log.Error("core>repo>gaugeMaster: gauge master not found during maintenance plan update: "+err.Error(), reqID)
			return errors.ResponseNotFoundError("gauge master not found")
		}
	}
	log.Info("=============gaugeMasterID===============>>>>>"+strconv.Itoa(gaugeMasterID), "")

	columnStr := strings.Join(columns, ", ")
	if columnStr != "" {
		query := "UPDATE gauge_master SET " + columnStr + " WHERE uuid = ? AND deleted_at IS NULL"
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			log.Error("core>repo>gaugeMaster: partial update failed: "+err.Error(), reqID)
			return errors.ResponseInternalServerError("failed to update gauge master")
		}
	}

	if maintenanceRequired {
		if _, err := tx.ExecContext(ctx,
			"UPDATE gauge_maintenance_plans SET deleted_at = NOW() WHERE gauge_id = ? AND deleted_at IS NULL",
			gaugeMasterID); err != nil {
			log.Error("core>repo>gaugeMaster: failed to remove existing maintenance plans: "+err.Error(), reqID)
			return errors.ResponseInternalServerError("failed to replace gauge maintenance plans")
		}

		insertPlanQuery := `INSERT INTO gauge_maintenance_plans (
			gauge_id, frequency, by_internal, by_external, checksheet_path,
			last_maintenance_date, remark, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
		log.Info("=============insertPlanQuery===============>>>>>"+insertPlanQuery, "")
		log.Info("=============insertPlanQuery===============>>>>>"+fmt.Sprintf("%+v", gaugeMaster.GaugeMaintenancePlan), "")

		for _, plan := range gaugeMaster.GaugeMaintenancePlan {
			lastMaintenanceDate, ok := toSQLDate(plan.LastMaintenanceDate)
			if !ok {
				return errors.ResponseBadRequestError("invalid lastMaintenanceDate in gauge maintenance plan")
			}
			log.Info("=============insertPlanQuery===============>>>>>"+fmt.Sprintf("%+v", plan), "")

			if _, err := tx.ExecContext(ctx, insertPlanQuery,
				gaugeMasterID,
				plan.Frequency,
				plan.ByInternal,
				plan.ByExternal,
				plan.ChecksheetPath,
				lastMaintenanceDate,
				plan.Remark,
				gaugeMaster.UpdatedBy,
			); err != nil {
				log.Error("core>repo>gaugeMaster: failed to insert replacement maintenance plan: "+err.Error(), reqID)
				return errors.ResponseInternalServerError("failed to create replacement gauge maintenance plan")
			}
		}
	} else if maintenanceNotRequired {
		if _, err := tx.ExecContext(ctx,
			"UPDATE gauge_maintenance_plans SET deleted_at = NOW() WHERE gauge_id = ? AND deleted_at IS NULL",
			gaugeMasterID); err != nil {
			log.Error("core>repo>gaugeMaster: failed to delete maintenance plans when maintenance is disabled: "+err.Error(), reqID)
			return errors.ResponseInternalServerError("failed to remove gauge maintenance plans")
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>gaugeMaster: partial update transaction commit failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError("failed to complete gauge master update")
	}

	log.Info("core>repo>gaugeMaster: PartialUpdateGaugeMaster completed for gauge master id "+gaugeMaster.UUID, reqID)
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
		return errors.ResponseInternalServerError("failed to delete gauge master")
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
		return gaugeMasterEntity, errors.ResponseNotFoundError("gauge master not found")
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
		return 0, nil, errors.ResponseInternalServerError("failed to count gauge masters")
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
		return 0, nil, errors.ResponseInternalServerError("failed to list gauge masters")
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
		return nil, errors.ResponseInternalServerError("failed to get gauge master details")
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
		return nil, errors.ResponseInternalServerError("failed to get gauge maintenance plans")
	}

	maintenancePlans := make([]entity.GaugeMaintenancePlan, 0, len(maintenancePlanModels))
	for _, maintenancePlanModel := range maintenancePlanModels {
		maintenancePlans = append(maintenancePlans, converter.GaugeMaintenancePlanModelToGaugeMaintenancePlanEntity(maintenancePlanModel))
	}

	return maintenancePlans, nil
}

func gaugeIDFirstWord(value string) string {
	words := strings.Fields(strings.TrimSpace(value))
	if len(words) == 0 {
		return "Plant"
	}
	return sanitizeGaugeIDPart(words[0])
}

func gaugeBUCode(code, name string) string {
	code = sanitizeGaugeIDPart(code)
	nameWords := strings.Fields(strings.TrimSpace(name))
	if code == "" {
		if len(nameWords) == 0 {
			return "BU"
		}
		return sanitizeGaugeIDPart(nameWords[0])
	}

	if len(nameWords) == 0 {
		return code
	}

	firstNameWord := sanitizeGaugeIDPart(nameWords[0])
	if strings.Contains(strings.ToUpper(code), strings.ToUpper(firstNameWord)) {
		return code
	}

	return code + "-" + firstNameWord
}
