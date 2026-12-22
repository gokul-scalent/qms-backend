package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/internal/converter"
	"github.com/scalent.io/qms-backend/model"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/errors"
	filterPkg "github.com/scalent.io/qms-backend/pkg/filter"
	"github.com/scalent.io/qms-backend/pkg/log"
	"github.com/scalent.io/qms-backend/services/core/service"
)

// GaugeMasterRepoImpl implements service.GaugeMasterRepo on MySQL.
type GaugeMasterRepoImpl struct {
	db *sqlx.DB
}

// NewGaugeMasterRepoImpl returns a GaugeMasterRepoImpl backed by db.
func NewGaugeMasterRepoImpl(db *sqlx.DB) (*GaugeMasterRepoImpl, error) {
	return &GaugeMasterRepoImpl{
		db: db,
	}, nil
}

// CreateGaugeMaster consumes the next serial for gauge.IDStem and inserts the gauge,
// both in one transaction, and returns the gauge uuid. The upsert holds a row
// lock on the stem until commit, so concurrent creates for the same stem get
// consecutive serials. A failed insert rolls the counter back, so no serial is
// consumed. Soft delete never touches the counter, so serials are not reused.
// A duplicate key returns 409; an unknown plant, BU, department or user returns 400.
func (r *GaugeMasterRepoImpl) CreateGaugeMaster(ctx context.Context, gauge entity.GaugeMaster) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: CreateGaugeMaster started", reqID)
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error("core>repo>gauge: CreateGaugeMaster begin transaction failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback() // no-op after Commit

	// LAST_INSERT_ID(expr) makes the new serial readable from the result on both
	// the insert path (first serial is 1) and the update path (increment).
	res, err := tx.ExecContext(ctx,
		"INSERT INTO gauge_id_sequences (stem, last_serial) VALUES (?, LAST_INSERT_ID(1)) "+
			"ON DUPLICATE KEY UPDATE last_serial = LAST_INSERT_ID(last_serial + 1)",
		gauge.IDStem)
	if err != nil {
		log.Error("core>repo>gauge: CreateGaugeMaster sequence upsert failed: "+err.Error(), reqID)
		return "", gaugeMapWriteError(err)
	}
	serial, err := res.LastInsertId()
	if err != nil || serial < 1 {
		log.Error("core>repo>gauge: CreateGaugeMaster read serial failed", reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	gaugeID := service.FormatGaugeID(gauge.IDStem, uint32(serial))
	if len(gaugeID) > commonConstants.GaugeIDMaxLength {
		// The serial outgrew the column; the deferred rollback releases it.
		log.Error("core>repo>gauge: CreateGaugeMaster gauge id too long: "+gaugeID, reqID)
		return "", errors.ResponseBadRequestError("gauge id is too long")
	}

	lastCalibration := gauge.RegistrationDate
	if gauge.LastCalibrationDate != nil {
		lastCalibration = *gauge.LastCalibrationDate
	}
	var deptID sql.NullInt64
	if gauge.DeptID != nil {
		deptID = sql.NullInt64{Int64: *gauge.DeptID, Valid: true}
	}
	_, err = tx.ExecContext(ctx,
		"INSERT INTO gauge_master (uuid, gauge_id, gauge_desc, plant_id, bu_id, gauge_type, go_nogo, gauge_location, "+
			"make, model, sr_no, standards, `range`, l_c, dept_id, payment_conditions, registration_date, gauge_status, "+
			"remark, calibration_frequency_months, last_calibration_date, next_calibration_date, maintenance_required, "+
			"newly_purchased, purchase_remark, created_by, updated_by, created_at, updated_at) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)",
		gauge.UUID, gaugeID, gauge.GaugeDesc, gauge.PlantID, gauge.BuID, gauge.GaugeType, gauge.GoNogo, gauge.GaugeLocation,
		plantNullString(gauge.Make), plantNullString(gauge.Model), plantNullString(gauge.SrNo),
		plantNullString(gauge.Standards), plantNullString(gauge.Range), plantNullString(gauge.LC),
		deptID, plantNullString(gauge.PaymentConditions), gauge.RegistrationDate, gauge.GaugeStatus,
		plantNullString(gauge.Remark), gauge.CalibrationFrequencyMonths, lastCalibration, gauge.NextCalibrationDate,
		gauge.MaintenanceRequired, gauge.NewlyPurchased, plantNullString(gauge.PurchaseRemark),
		gauge.ActorID, gauge.ActorID, time.Now().UTC())
	if err != nil {
		log.Error("core>repo>gauge: CreateGaugeMaster insert failed: "+err.Error(), reqID)
		return "", gaugeMapWriteError(err)
	}
	if err := tx.Commit(); err != nil {
		log.Error("core>repo>gauge: CreateGaugeMaster commit failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>gauge: CreateGaugeMaster completed", reqID)
	return gauge.UUID, nil
}

// gaugeMapWriteError maps a duplicate key (1062) to 409, a foreign key
// violation (1452) to 400, and everything else to a generic 500. The caller
// has already logged the real error; no driver text reaches the client.
func gaugeMapWriteError(err error) errors.Response {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) {
		switch myErr.Number {
		case mysqlDuplicateEntry:
			return errors.ResponseConflictError("gauge already exists")
		case mysqlForeignKeyViolation:
			return errors.ResponseBadRequestError("plant, business unit, department or user does not exist")
		}
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}

// gaugeDetailSelect reads a gauge with the names of its plant, business unit,
// department and the users who created and last updated it. Joins do not filter
// on the lookup tables' deleted_at, so a gauge keeps its names after a plant or
// business unit is retired. The department join is a LEFT JOIN because it is optional.
const gaugeDetailSelect = "SELECT g.id, g.uuid, g.gauge_id, g.gauge_desc, g.plant_id, p.plant_name, g.bu_id, " +
	"b.code AS bu_code, b.name AS bu_name, g.gauge_type, g.go_nogo, g.gauge_location, g.make, g.model, g.sr_no, " +
	"g.standards, g.`range`, g.l_c, g.dept_id, d.department_name, g.payment_conditions, g.registration_date, " +
	"g.gauge_status, g.remark, g.calibration_frequency_months, g.last_calibration_date, g.next_calibration_date, " +
	"g.maintenance_required, g.newly_purchased, g.purchase_remark, g.created_by, g.updated_by, " +
	"TRIM(CONCAT(cu.first_name, ' ', COALESCE(cu.last_name, ''))) AS created_by_name, " +
	"TRIM(CONCAT(uu.first_name, ' ', COALESCE(uu.last_name, ''))) AS updated_by_name, " +
	"g.created_at, g.updated_at, g.deleted_at " +
	"FROM gauge_master g " +
	"JOIN plants p ON p.id = g.plant_id " +
	"JOIN business_units b ON b.id = g.bu_id " +
	"LEFT JOIN departments d ON d.id = g.dept_id " +
	"JOIN users cu ON cu.id = g.created_by " +
	"JOIN users uu ON uu.id = g.updated_by"

// GetGaugeMasterByUUID returns the active gauge with the given uuid, or 404 when it
// does not exist or has been soft deleted.
func (r *GaugeMasterRepoImpl) GetGaugeMasterByUUID(ctx context.Context, uuid string) (entity.GaugeMaster, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: GetGaugeMasterByUUID started", reqID)
	var m model.GaugeMaster
	err := r.db.GetContext(ctx, &m, gaugeDetailSelect+" WHERE g.uuid = ? AND g.deleted_at IS NULL", uuid)
	if err != nil {
		log.Error("core>repo>gauge: GetGaugeMasterByUUID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.GaugeMaster{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.GaugeMaster{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>gauge: GetGaugeMasterByUUID completed", reqID)
	return converter.GaugeMasterModelToGaugeMasterEntity(m), nil
}

// gaugeLikeEscaper escapes LIKE wildcards so a search term matches literally.
var gaugeLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// gaugeListSelect reads the nine list columns. created_by_name is built from the
// creating user; joins do not filter on the lookup tables' deleted_at.
const gaugeListSelect = "SELECT g.uuid, g.gauge_id, g.gauge_desc, g.gauge_type, p.plant_name, b.name AS bu_name, " +
	"g.created_at, TRIM(CONCAT(cu.first_name, ' ', COALESCE(cu.last_name, ''))) AS created_by_name, g.gauge_status " +
	"FROM gauge_master g " +
	"JOIN plants p ON p.id = g.plant_id " +
	"JOIN business_units b ON b.id = g.bu_id " +
	"JOIN users cu ON cu.id = g.created_by"

// ListGaugeMasters returns the total number of active gauges matching the search and
// filters, and one page of them. Filter and sort fields come only from
// model.GaugeMasterModelMap; the search term and all filter values are bound as
// parameters. The default order is newest first.
func (r *GaugeMasterRepoImpl) ListGaugeMasters(ctx context.Context, filter *filters.ListFilter) (int, []entity.GaugeMasterListItem, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: ListGaugeMasters started", reqID)
	conditions := []string{"g.deleted_at IS NULL"}
	args := []interface{}{}
	filterClauses, filterArgs := filterPkg.CreateFilterStr(filter.Filters, model.GaugeMasterModelMap)
	for _, clause := range filterClauses {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}
	args = append(args, filterArgs...)
	if search := strings.TrimSpace(filter.SearchString); search != "" {
		like := "%" + gaugeLikeEscaper.Replace(search) + "%"
		conditions = append(conditions, "(g.gauge_id LIKE ? OR g.gauge_desc LIKE ?)")
		args = append(args, like, like)
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	// All whitelisted filter fields and the search columns are on g, so the count needs no joins.
	var count int
	if err := r.db.GetContext(ctx, &count, "SELECT COUNT(*) FROM gauge_master g"+where, args...); err != nil {
		log.Error("core>repo>gauge: ListGaugeMasters count failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	orderBy := filterPkg.CreateSortStr(filter.SortOption, model.GaugeMasterModelMap)
	if orderBy == "" {
		orderBy = " ORDER BY g.created_at DESC, g.id DESC"
	}
	page := filter.Page
	if page < 1 {
		page = 1
	}
	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)
	listArgs := append(append([]interface{}{}, args...), offset, commonConstants.NO_OF_RECORDS_PER_PAGE)
	rows := []model.GaugeMasterListRow{}
	if err := r.db.SelectContext(ctx, &rows, gaugeListSelect+where+orderBy+" LIMIT ?,?", listArgs...); err != nil {
		log.Error("core>repo>gauge: ListGaugeMasters select failed: "+err.Error(), reqID)
		return 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	items := make([]entity.GaugeMasterListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, converter.GaugeMasterListRowModelToGaugeMasterListItemEntity(row))
	}
	log.Info("core>repo>gauge: ListGaugeMasters completed", reqID)
	return count, items, nil
}

// ListGaugeMasterDropdown returns the light gauge list (id, uuid, gauge_desc, gauge_id)
// of active gauges, ordered by gauge_id. It reads gauge_master only, with no joins.
// Zero-valued query fields are not applied. All values are bound as parameters;
// the result is deliberately not paginated (Requirement 9.1) and is never nil.
func (r *GaugeMasterRepoImpl) ListGaugeMasterDropdown(ctx context.Context, q entity.GaugeMasterDropdownQuery) ([]entity.GaugeMasterDropdownItem, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: ListGaugeMasterDropdown started", reqID)
	conditions := []string{"deleted_at IS NULL"}
	args := []interface{}{}
	if q.PlantID > 0 {
		conditions = append(conditions, "plant_id = ?")
		args = append(args, q.PlantID)
	}
	if q.BuID > 0 {
		conditions = append(conditions, "bu_id = ?")
		args = append(args, q.BuID)
	}
	if status := strings.TrimSpace(q.GaugeStatus); status != "" {
		conditions = append(conditions, "gauge_status = ?")
		args = append(args, status)
	}
	if search := strings.TrimSpace(q.Search); search != "" {
		like := "%" + gaugeLikeEscaper.Replace(search) + "%"
		conditions = append(conditions, "(gauge_id LIKE ? OR gauge_desc LIKE ?)")
		args = append(args, like, like)
	}
	query := "SELECT id, uuid, gauge_desc, gauge_id FROM gauge_master WHERE " +
		strings.Join(conditions, " AND ") + " ORDER BY gauge_id ASC"
	rows := []model.GaugeMasterDropdownRow{}
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		log.Error("core>repo>gauge: ListGaugeMasterDropdown select failed: "+err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	items := make([]entity.GaugeMasterDropdownItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, converter.GaugeMasterDropdownRowModelToGaugeMasterDropdownItemEntity(row))
	}
	log.Info("core>repo>gauge: ListGaugeMasterDropdown completed", reqID)
	return items, nil
}

// UpdateGaugeMaster replaces the editable columns of the active gauge with the given
// uuid. It never sets id, uuid, gauge_id, created_by or created_at. updated_at is
// set explicitly to the current UTC time. MySQL reports 0 affected rows when the
// new values equal the stored ones (possible within the same second), so a missing
// row is confirmed with an existence check before returning 404.
func (r *GaugeMasterRepoImpl) UpdateGaugeMaster(ctx context.Context, uuid string, gauge entity.GaugeMaster) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: UpdateGaugeMaster started", reqID)
	if gauge.LastCalibrationDate == nil {
		return errors.ResponseBadRequestError("lastCalibrationDate is required")
	}
	var deptID sql.NullInt64
	if gauge.DeptID != nil {
		deptID = sql.NullInt64{Int64: *gauge.DeptID, Valid: true}
	}
	res, err := r.db.ExecContext(ctx,
		"UPDATE gauge_master SET gauge_desc = ?, plant_id = ?, bu_id = ?, gauge_type = ?, go_nogo = ?, "+
			"gauge_location = ?, make = ?, model = ?, sr_no = ?, standards = ?, `range` = ?, l_c = ?, dept_id = ?, "+
			"payment_conditions = ?, registration_date = ?, gauge_status = ?, remark = ?, "+
			"calibration_frequency_months = ?, last_calibration_date = ?, next_calibration_date = ?, "+
			"maintenance_required = ?, newly_purchased = ?, purchase_remark = ?, updated_by = ?, updated_at = ? "+
			"WHERE uuid = ? AND deleted_at IS NULL",
		gauge.GaugeDesc, gauge.PlantID, gauge.BuID, gauge.GaugeType, gauge.GoNogo,
		gauge.GaugeLocation, plantNullString(gauge.Make), plantNullString(gauge.Model), plantNullString(gauge.SrNo),
		plantNullString(gauge.Standards), plantNullString(gauge.Range), plantNullString(gauge.LC), deptID,
		plantNullString(gauge.PaymentConditions), gauge.RegistrationDate, gauge.GaugeStatus, plantNullString(gauge.Remark),
		gauge.CalibrationFrequencyMonths, *gauge.LastCalibrationDate, gauge.NextCalibrationDate,
		gauge.MaintenanceRequired, gauge.NewlyPurchased, plantNullString(gauge.PurchaseRemark),
		gauge.ActorID, time.Now().UTC(), uuid)
	if err != nil {
		log.Error("core>repo>gauge: UpdateGaugeMaster failed: "+err.Error(), reqID)
		return gaugeMapWriteError(err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>gauge: UpdateGaugeMaster rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if affected == 0 {
		var n int
		if err := r.db.GetContext(ctx, &n,
			"SELECT COUNT(*) FROM gauge_master WHERE uuid = ? AND deleted_at IS NULL", uuid); err != nil {
			log.Error("core>repo>gauge: UpdateGaugeMaster existence check failed: "+err.Error(), reqID)
			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
		if n == 0 {
			return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
	}
	log.Info("core>repo>gauge: UpdateGaugeMaster completed", reqID)
	return nil
}

// DeleteGaugeMaster soft deletes the active gauge with the given uuid by setting
// deleted_at, updated_by and updated_at. It returns 404 when no active row
// matches. gauge_id_sequences is never touched, so serials are not reused.
func (r *GaugeMasterRepoImpl) DeleteGaugeMaster(ctx context.Context, uuid string, userID int64) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: DeleteGaugeMaster started", reqID)
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		"UPDATE gauge_master SET deleted_at = ?, updated_by = ?, updated_at = ? WHERE uuid = ? AND deleted_at IS NULL",
		now, userID, now, uuid)
	if err != nil {
		log.Error("core>repo>gauge: DeleteGaugeMaster failed: "+err.Error(), reqID)
		return gaugeMapWriteError(err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>gauge: DeleteGaugeMaster rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if affected == 0 {
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}
	log.Info("core>repo>gauge: DeleteGaugeMaster completed", reqID)
	return nil
}

var _ service.GaugeMasterRepo = (*GaugeMasterRepoImpl)(nil)

// GetPlantNameByID returns the name of the active plant with the given id.
// A missing or soft-deleted plant returns 404; the service turns that into a
// field error on plantId.
func (r *GaugeMasterRepoImpl) GetPlantNameByID(ctx context.Context, plantID int64) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: GetPlantNameByID started", reqID)
	var name string
	err := r.db.GetContext(ctx, &name, "SELECT plant_name FROM plants WHERE id = ? AND deleted_at IS NULL", plantID)
	if err != nil {
		log.Error("core>repo>gauge: GetPlantNameByID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return "", errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>gauge: GetPlantNameByID completed", reqID)
	return name, nil
}

// GetBusinessUnitForGaugeMaster returns the code and plant id of the active business
// unit with the given id, so the service can check the BU belongs to the plant.
// A missing or soft-deleted business unit returns 404.
func (r *GaugeMasterRepoImpl) GetBusinessUnitForGaugeMaster(ctx context.Context, buID int64) (string, int64, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: GetBusinessUnitForGaugeMaster started", reqID)
	var row struct {
		Code    string `db:"code"`
		PlantID int64  `db:"plant_id"`
	}
	err := r.db.GetContext(ctx, &row, "SELECT code, plant_id FROM business_units WHERE id = ? AND deleted_at IS NULL", buID)
	if err != nil {
		log.Error("core>repo>gauge: GetBusinessUnitForGaugeMaster failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return "", 0, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return "", 0, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>gauge: GetBusinessUnitForGaugeMaster completed", reqID)
	return row.Code, row.PlantID, nil
}

// DepartmentExists reports whether an active (not soft-deleted) department has the given id.
func (r *GaugeMasterRepoImpl) DepartmentExists(ctx context.Context, deptID int64) (bool, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>gauge: DepartmentExists started", reqID)
	var n int
	if err := r.db.GetContext(ctx, &n, "SELECT COUNT(*) FROM departments WHERE id = ? AND deleted_at IS NULL", deptID); err != nil {
		log.Error("core>repo>gauge: DepartmentExists failed: "+err.Error(), reqID)
		return false, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	log.Info("core>repo>gauge: DepartmentExists completed", reqID)
	return n > 0, nil
}
