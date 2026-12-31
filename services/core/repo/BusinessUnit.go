package repo

import (
	"context"
	"database/sql"
	stdErrors "errors"
	"strings"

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

// MySQL error number: 1062 is a duplicate key violation.
const mysqlDuplicateEntry uint16 = 1062

// buColumns is the explicit column list used by every business unit read.
// The joined plant identifiers are aliased to the model's db tags.
const buColumns = "bu.id, bu.uuid, bu.plant_id, bu.code, bu.name, bu.status, bu.created_at, bu.updated_at, p.uuid AS plant_uuid, p.plant_name AS plant_name"

// buFrom is the joined read source; every list query joins plants.
const buFrom = " FROM business_units bu INNER JOIN plants p ON bu.plant_id = p.id"

// buLikeEscaper escapes LIKE wildcards so a search term matches literally.
var buLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// BURepoImpl implements service.BURepo on MySQL.
type BURepoImpl struct {
	db *sqlx.DB
}

// NewBURepoImpl returns a BURepoImpl backed by db.
func NewBURepoImpl(db *sqlx.DB) (*BURepoImpl, error) {
	return &BURepoImpl{
		db: db,
	}, nil
}

// CreateBU inserts a business unit and returns its uuid. A duplicate active
// code returns 409.
func (r *BURepoImpl) CreateBU(ctx context.Context, bu entity.BusinessUnit) (string, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>bu: CreateBU started", reqID)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("core>repo>bu: CreateBU begin tx failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO business_units (plant_id, code, name, status)
		 VALUES (?, ?, ?, ?)`,
		bu.PlantID,
		bu.Code,
		bu.Name,
		buStatusOrDefault(bu.Status),
	)
	if err != nil {
		log.Error("core>repo>bu: CreateBU failed: "+err.Error(), reqID)
		return "", buMapWriteError(err)
	}

	buID, err := result.LastInsertId()
	if err != nil {
		log.Error("core>repo>bu: CreateBU last insert id failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	var buUUID string
	if err := tx.QueryRowContext(ctx, `SELECT uuid FROM business_units WHERE id = ?`, buID).Scan(&buUUID); err != nil {
		log.Error("core>repo>bu: CreateBU fetch uuid failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	if err := tx.Commit(); err != nil {
		log.Error("core>repo>bu: CreateBU commit failed: "+err.Error(), reqID)
		return "", errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>bu: CreateBU completed", reqID)
	return buUUID, nil
}

// GetBUByUUID returns a non-deleted business unit by its public uuid.
func (r *BURepoImpl) GetBUByUUID(ctx context.Context, uuid string) (entity.BusinessUnit, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>bu: GetBUByUUID started", reqID)

	var m model.BusinessUnit
	err := r.db.GetContext(ctx, &m, "SELECT "+buColumns+buFrom+" WHERE bu.uuid = ? AND bu.deleted_at IS NULL", uuid)
	if err != nil {
		log.Error("core>repo>bu: GetBUByUUID failed: "+err.Error(), reqID)
		if stdErrors.Is(err, sql.ErrNoRows) {
			return entity.BusinessUnit{}, errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
		}
		return entity.BusinessUnit{}, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	log.Info("core>repo>bu: GetBUByUUID completed", reqID)
	return converter.BUModelToBUEntity(m), nil
}

// ListBUs returns one page of non-deleted business units and the total count
// that matches the filters, search and optional plant scope. Filters and sort
// fields come only from model.BUModelMap; all values are bound as parameters.
func (r *BURepoImpl) ListBUs(ctx context.Context, filter *filters.ListFilter, plantUUID string) (int, int, []entity.BusinessUnit, errors.Response) {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>bu: ListBUs started", reqID)

	var totalRecords int
	totalQuery := "SELECT COUNT(*) FROM business_units bu WHERE bu.deleted_at IS NULL"

	if err := r.db.GetContext(ctx, &totalRecords, totalQuery); err != nil {
		log.Error("core>repo>bu: ListBUs total count failed: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	conditions := []string{"bu.deleted_at IS NULL"}
	args := []interface{}{}

	filterClauses, filterArgs := filterPkg.CreateFilterStr(filter.Filters, model.BUModelMap)

	for _, clause := range filterClauses {
		if strings.TrimSpace(clause) != "" {
			conditions = append(conditions, clause)
		}
	}

	args = append(args, filterArgs...)

	if search := strings.TrimSpace(filter.SearchString); search != "" {
		like := "%" + buLikeEscaper.Replace(search) + "%"
		conditions = append(conditions, "(bu.code LIKE ? OR bu.name LIKE ?)")
		args = append(args, like, like)
	}

	if plantUUID = strings.TrimSpace(plantUUID); plantUUID != "" {
		conditions = append(conditions, "bu.plant_id = (SELECT id FROM plants WHERE uuid = ? AND deleted_at IS NULL)")
		args = append(args, plantUUID)
	}

	where := " WHERE " + strings.Join(conditions, " AND ")

	var totalFilteredRecords int

	filteredCountQuery := "SELECT COUNT(*) FROM business_units bu" + where

	if err := r.db.GetContext(ctx, &totalFilteredRecords, filteredCountQuery, args...); err != nil {
		log.Error("core>repo>bu: ListBUs filtered count failed: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	orderBy := filterPkg.CreateSortStr(filter.SortOption, model.BUModelMap)
	if orderBy == "" {
		orderBy = " ORDER BY bu.id ASC"
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}

	offset := commonConstants.NO_OF_RECORDS_PER_PAGE * (page - 1)

	listArgs := append([]interface{}{}, args...)
	listArgs = append(listArgs, offset, commonConstants.NO_OF_RECORDS_PER_PAGE)

	rows := []model.BusinessUnit{}

	query := "SELECT " + buColumns + buFrom + where + orderBy + " LIMIT ?,?"

	if err := r.db.SelectContext(ctx, &rows, query, listArgs...); err != nil {
		log.Error("core>repo>bu: ListBUs select failed: "+err.Error(), reqID)
		return 0, 0, nil, errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	bus := make([]entity.BusinessUnit, 0, len(rows))

	for _, row := range rows {
		bus = append(bus, converter.BUModelToBUEntity(row))
	}

	log.Info("core>repo>bu: ListBUs completed", reqID)
	return totalRecords, totalFilteredRecords, bus, nil
}

// UpdateBU replaces the editable fields of a non-deleted business unit. MySQL
// reports 0 affected rows for unchanged values, so a missing row is confirmed
// with an existence check before returning 404.
func (r *BURepoImpl) UpdateBU(ctx context.Context, uuid string, bu entity.BusinessUnit) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>bu: UpdateBU started", reqID)

	setClauses := []string{}
	args := []interface{}{}

	// Update plant only when plantUuid is supplied.
	if bu.PlantID > 0 {
		setClauses = append(setClauses, "plant_id = ?")
		args = append(args, bu.PlantID)
	}

	// Update code only when supplied.
	if strings.TrimSpace(bu.Code) != "" {
		setClauses = append(setClauses, "code = ?")
		args = append(args, strings.TrimSpace(bu.Code))
	}

	// Update name only when supplied.
	if strings.TrimSpace(bu.Name) != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, strings.TrimSpace(bu.Name))
	}

	// Update status only when supplied.
	if strings.TrimSpace(bu.Status) != "" {
		setClauses = append(setClauses, "status = ?")
		args = append(args, strings.TrimSpace(bu.Status))
	}

	// No fields supplied: verify that the BU exists and return.
	if len(setClauses) == 0 {
		var one int

		err := r.db.GetContext(
			ctx,
			&one,
			`SELECT 1
             FROM business_units
             WHERE uuid = ? AND deleted_at IS NULL`,
			uuid,
		)

		if err != nil {
			log.Error("core>repo>bu: UpdateBU existence check failed: "+err.Error(), reqID)

			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}

			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}

		log.Info("core>repo>bu: UpdateBU completed with no changes", reqID)
		return nil
	}

	query := `UPDATE business_units
              SET ` + strings.Join(setClauses, ", ") + `
              WHERE uuid = ? AND deleted_at IS NULL`

	args = append(args, uuid)

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error("core>repo>bu: UpdateBU failed: "+err.Error(), reqID)
		return buMapWriteError(err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>bu: UpdateBU rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	// MySQL may report zero affected rows when submitted values
	// are identical to the existing values.
	if affected == 0 {
		var one int

		err := r.db.GetContext(
			ctx,
			&one,
			`SELECT 1
             FROM business_units
             WHERE uuid = ? AND deleted_at IS NULL`,
			uuid,
		)

		if err != nil {
			log.Error("core>repo>bu: UpdateBU existence check failed: "+err.Error(), reqID)

			if stdErrors.Is(err, sql.ErrNoRows) {
				return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
			}

			return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
		}
	}

	log.Info("core>repo>bu: UpdateBU completed", reqID)
	return nil
}

// DeleteBU soft deletes a business unit by setting deleted_at. Returns 404
// when no non-deleted row matches.
func (r *BURepoImpl) DeleteBU(ctx context.Context, uuid string) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>bu: DeleteBU started", reqID)

	res, err := r.db.ExecContext(ctx, "UPDATE business_units SET deleted_at = CURRENT_TIMESTAMP WHERE uuid = ? AND deleted_at IS NULL", uuid)
	if err != nil {
		log.Error("core>repo>bu: DeleteBU failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		log.Error("core>repo>bu: DeleteBU rows affected failed: "+err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}
	if affected == 0 {
		log.Error("core>repo>bu: DeleteBU no matching row", reqID)
		return errors.ResponseNotFoundError(errors.NOT_FOUND_ERROR)
	}

	log.Info("core>repo>bu: DeleteBU completed", reqID)
	return nil
}

// buNullString stores empty optional strings as NULL.
func buNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// buStatusOrDefault returns ACTIVE when no status was supplied.
func buStatusOrDefault(s string) string {
	if s == "" {
		return "ACTIVE"
	}
	return s
}

// buMapWriteError maps MySQL duplicate key (1062) to 409 and everything
// else to a generic 500. The caller has already logged the real error.
func buMapWriteError(err error) errors.Response {
	var myErr *mysql.MySQLError
	if stdErrors.As(err, &myErr) && myErr.Number == mysqlDuplicateEntry {
		return errors.ResponseConflictError("business unit already exists")
	}
	return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
}
